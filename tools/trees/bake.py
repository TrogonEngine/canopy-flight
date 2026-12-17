"""Bake 3D leaf clusters into local cross sections with a CPU depth buffer."""

import math
import struct
import sys

import numpy as np
from numba import njit
from PIL import Image
from read import load
from scipy.spatial import cKDTree


@njit(cache=True)
def raster(points, uv, indices, texture, out, depth, leaf):
    h, w, _ = texture.shape
    for a, b, c in indices:
        x, y, z = points[a]
        dx, dy, dz = points[b, 0] - x, points[b, 1] - y, points[b, 2] - z
        ex, ey, ez = points[c, 0] - x, points[c, 1] - y, points[c, 2] - z
        det = dx * ey - ex * dy
        if abs(det) < 1e-7:
            continue
        light = 1.0
        if leaf:
            facing = abs(det) / math.sqrt(
                det * det + (dx * ez - dz * ex) ** 2 + (dy * ez - dz * ey) ** 2
            )
            light = 0.64 + 0.47 * facing
        for j in range(
            max(0, math.ceil(y + min(0.0, dy, ey))),
            min(len(out), math.floor(y + max(0.0, dy, ey)) + 1),
        ):
            for i in range(
                max(0, math.ceil(x + min(0.0, dx, ex))),
                min(len(out), math.floor(x + max(0.0, dx, ex)) + 1),
            ):
                u = ((i - x) * ey - (j - y) * ex) / det
                v = ((j - y) * dx - (i - x) * dy) / det
                if u < 0 or v < 0 or u + v > 1:
                    continue
                t = z + u * dz + v * ez
                if t <= depth[j, i]:
                    continue
                depth[j, i] = t
                tx = int((uv[a, 0] * (1 - u - v) + uv[b, 0] * u + uv[c, 0] * v) * w) % w
                ty = int((uv[a, 1] * (1 - u - v) + uv[b, 1] * u + uv[c, 1] * v) * h) % h
                for k in range(3):
                    out[j, i, k] = min(255.0, texture[ty, tx, k] * light)
                out[j, i, 3] = 255


def bake(name):
    rng = np.random.default_rng(47)
    src = load(name)
    leaf = src[name + "_leaves"][0]
    height = leaf[:, 1].max()
    scale = np.array([0.77, 1, 0.77], np.float32) / height
    sample = leaf[rng.choice(len(leaf), 20000)]
    centers = sample[rng.choice(len(sample), 32, replace=False)]
    for _ in range(12):
        labels = cKDTree(centers).query(sample)[1]
        centers = np.array([sample[labels == j].mean(0) for j in range(32)])
    # Assign each triangle to a local cluster. The last three tiles
    # include the entire tree for the low detail version.
    sets = []
    for k, (p, n, uv, tri) in src.items():
        isleaf = k.endswith("_leaves")
        wood = k == name or k.endswith("_trunk")
        tex = name if wood else k
        if name == "tree_small_02" and not wood and not isleaf:
            tex = name + "_branch"
        color = np.asarray(Image.open(tex + "_diff_1k.jpg").convert("RGB"))
        if not wood:
            group = cKDTree(centers).query(p[tri[:, 0]])[1]
            order = group.argsort()
            chunks = np.split(
                tri[order], np.bincount(group, minlength=32).cumsum()[:-1]
            )
        else:
            chunks = [None] * 32
        sets.append((p, uv, color, isleaf, chunks + [tri]))
    atlas = np.zeros((1024, 1024, 4), np.uint8)
    cards = []
    for idx in range(33):
        parts = []
        for p, uv, tex, isleaf, chunks in sets:
            tris = chunks[idx]
            if tris is None or not len(tris):
                continue
            ids, remap = np.unique(tris.ravel(), return_inverse=True)
            parts.append((p[ids], uv[ids], remap.reshape(-1, 3), tex, isleaf))
        phi = rng.uniform(0, math.pi)
        x = np.array([math.cos(phi), 0, math.sin(phi)])
        z = np.array([-math.sin(phi), 0, math.cos(phi)])
        y = np.array([0.0, 1.0, 0.0])
        for axis, (a, b) in enumerate([(x, y), (z, y), (x, z)]):
            # Keep the silhouettes at the edges of the tree soft.
            tile = 3 * idx + axis
            ox, oy = (tile % 10) * 102, (tile // 10) * 102
            basis = np.stack([a, b, np.cross(a, b)], axis=1).astype("f")
            projected = [
                (p @ basis, uv, tri, tex, leaf) for p, uv, tri, tex, leaf in parts
            ]
            lo = np.min([p.min(0) for p, *_ in projected], axis=0)
            hi = np.max([p.max(0) for p, *_ in projected], axis=0)
            mid = (lo + hi) * 0.5
            for u, v in [(0, 0), (1, 0), (0, 1), (1, 1)]:
                point = lo + (hi - lo) * [u, v, 0.5]
                pos = point @ basis.T * scale
                normal = (
                    (point - mid) @ basis.T / (hi - lo).max()
                    + np.array([0, 0.49, 0])
                    + (mid @ basis.T * scale - [0, 0.58, 0]) * 0.94
                )
                normal /= np.linalg.norm(normal)
                cards.append(
                    [*pos, *normal, (ox + 4 + u * 94) / 1024, (oy + 4 + v * 94) / 1024]
                )
            canvas = np.zeros((306, 306, 4), np.uint8)
            depth = np.full((306, 306), -np.inf, np.float32)
            for p, uv, tri, tex, isleaf in projected:
                p = (p - lo) * (282 / (hi - lo))
                p[:, :2] += 11.5
                raster(p, uv, tri, tex, canvas, depth, isleaf)
            # Box resolve in premultiplied space, storing straight alpha.
            sums = canvas.reshape(102, 3, 102, 3, 4).sum((1, 3), dtype=np.int32)
            dest = atlas[oy : oy + 102, ox : ox + 102]
            dest[:, :, :3] = sums[:, :, :3] * 255 // np.maximum(255, sums[:, :, 3:])
            dest[:, :, 3] = sums[:, :, 3] // 9
    Image.fromarray(atlas).save(name + ".png")
    trunk = np.load(name + ".trunk.npy")
    # Decimating a thin branch can collapse it into two coincident
    # faces with opposing normals and a zero-length vertex normal.
    triangles = trunk.reshape(-1, 3, 8)
    valid = np.all(np.linalg.norm(triangles[:, :, 3:6], axis=2) > 0.01, axis=1)
    trunk = triangles[valid].reshape(-1, 8)
    trunk[:, :3] *= scale
    trunk[:, 3:6] /= scale
    trunk[:, 3:6] /= np.maximum(
        1e-8, np.linalg.norm(trunk[:, 3:6], axis=1, keepdims=True)
    )
    trunk, ids = np.unique(trunk, axis=0, return_inverse=True)
    with open(name + ".mesh", "wb") as f:
        f.write(struct.pack("<III", len(trunk), len(ids), len(cards)))
        f.write(trunk.astype("<f4").tobytes())
        f.write(ids.astype("<u2").tobytes())
        f.write(np.array(cards, dtype="<f4").tobytes())
    print(name, len(trunk), len(ids) // 3, len(cards), flush=True)


for name in sys.argv[1:]:
    bake(name)
