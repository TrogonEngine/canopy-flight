"""Run in Blender with the unpacked Poly Haven files in the current directory."""

import os
import sys

sys.path.insert(0, os.getcwd())
import bmesh
import bpy
import numpy as np
from read import load

for name in ["island_tree_01", "island_tree_02", "island_tree_03", "tree_small_02"]:
    d = load(name)
    p, n, uv, tri = d.get(name, d.get(name + "_trunk"))
    tree = bpy.data.meshes.new(name)
    tree.from_pydata(p.tolist(), [], tri.tolist())
    layer = tree.uv_layers.new()
    layer.data.foreach_set("uv", uv[tri.flatten()].ravel())
    bm = bmesh.new()
    bm.from_mesh(tree)
    bmesh.ops.remove_doubles(bm, verts=bm.verts[:], dist=0.00001)
    bm.to_mesh(tree)
    bm.free()
    obj = bpy.data.objects.new(name, tree)
    bpy.context.collection.objects.link(obj)
    mod = obj.modifiers.new("LOD", "DECIMATE")
    mod.ratio = 1450 / len(tri)
    mod.use_collapse_triangulate = True
    dg = bpy.context.evaluated_depsgraph_get()
    mesh = obj.evaluated_get(dg).data
    verts = []
    for t in mesh.loop_triangles:
        for i in t.loops:
            v = mesh.vertices[mesh.loops[i].vertex_index]
            verts.append([*v.co, *v.normal, *mesh.uv_layers.active.data[i].uv])
    print(name, len(verts) // 3, flush=True)
    np.save(name + ".trunk.npy", np.asarray(verts, dtype=np.float32))
