package main

import (
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

type branchTree struct {
	tips                             []v3
	wood, leaves, farWood, farLeaves gfx.MeshID
}

const treeSpread = .33

func (v *view) growBroadleaf(seed uint64, boughs int, detail bool) (gfx.MeshID, gfx.MeshID, []v3) {
	m, err := render.BroadleafTree(seed, boughs, treeSpread, detail)
	if err != nil {
		v.err = err
		return 0, 0, nil
	}
	// Adapt the engine meshes to the forest shader's bark selector and
	// vertex colours. Save wind weights and UVs on the foliage.
	for i := 0; i < len(m.Wood.Vertices); i += 12 {
		p := m.Wood.Vertices[i : i+12]
		p[6] = -1 - p[6]
		p[8], p[9], p[10] = .154, .099, .061
	}
	for j, sky := range m.LeafLight {
		p := m.Leaves.Vertices[j*12:][:12]
		l := (.48 + .81*p[7]) * (.28 + sky) * (.74 + .51*p[1])
		p[11] = l // keep tangent.xyz for per-leaf lighting
	}
	return v.upload(&geometry{MeshData: m.Wood}), v.upload(&geometry{MeshData: m.Leaves}), m.BranchTips
}

func (t branchTree) plant(g *grove, n *nursery, root v3, angle, height, radius, brightness float32, tint v3) matrix {
	width := radius / treeSpread
	transform := at(root).Mul4(yaw(angle)).Mul4(scale(width, height, width))
	stem := gfx.Instance{Mesh: t.wood, Material: n.material, Transform: transform, Color: white.Mul(brightness).Vec4(1)}
	crown := gfx.Instance{Mesh: t.leaves, Material: n.branchMat, Transform: transform, Color: tint.Vec4(1)}
	g.near = append(g.near, stem, crown)
	stem.Mesh, crown.Mesh = t.farWood, t.farLeaves
	g.far = append(g.far, stem, crown)
	return transform
}

// Choose an actual twig on the side facing the flight corridor.
func (t branchTree) anchor(transform matrix, side, level float32) v3 {
	var best v3
	score := float32(-1e8)
	for _, tip := range t.tips {
		p := transform.Mul4x1(tip.Vec4(0)).Vec3()
		if s := -side*p[0] - 1.2*abs(p[1]-level); s > score {
			best, score = p, s
		}
	}
	return transform.Col(3).Vec3().Add(best)
}

// The grouped forest expects a crown-centred pivot and a uniform scale.
// Keep the original ground transform on both rendered meshes.
func branchBounds(in gfx.Instance) gfx.Instance {
	center := in.Transform.Col(3).Vec3().Add(in.Transform.Col(1).Vec3().Mul(.8))
	size := in.Transform.Col(0).Vec3().Len() * treeSpread
	in.Transform = at(center).Mul4(uniform(size))
	return in
}
