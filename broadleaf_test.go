package main

import (
	"slices"
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
)

func TestBroadleafPlacement(t *testing.T) {
	n := nursery{material: 8, branchMat: 9, broad: 10, simple: 11}
	tree := branchTree{wood: 1, leaves: 2, farWood: 3, farLeaves: 4, tips: []v3{{.2, .72, 0}, {-.23, .92, .06}}}
	var g grove
	root := v3{8, 132, -9}
	transform := tree.plant(&g, &n, root, .37, 14, 3, 1, white)
	for _, level := range [][]gfx.Instance{g.near, g.far} {
		if len(level) != 2 || level[0].Transform != transform || level[1].Transform != transform || level[0].Material != n.material || level[1].Material != n.branchMat {
			t.Fatal("inconsistent branch or foliage transform")
		}
	}
	if g.near[0].Mesh != tree.wood || g.near[1].Mesh != tree.leaves || g.far[0].Mesh != tree.farWood || g.far[1].Mesh != tree.farLeaves {
		t.Fatal("missing detail level")
	}
	for _, side := range []float32{-1, 1} {
		p := tree.anchor(transform, side, 11)
		if (p[0]-root[0])*side >= 0 || !slices.ContainsFunc(tree.tips, func(tip v3) bool { return transform.Mul4x1(tip.Vec4(1)).Vec3().Sub(p).Len() < 1e-4 }) {
			t.Fatal("decoration missed the branch")
		}
	}
	bound := branchBounds(g.far[1])
	if bound.Transform.Col(3).Vec3().Sub(root.Add(up.Mul(.8*14))).Len() > .001 || abs(bound.Transform.Col(0).Vec3().Len()-3) > .001 {
		t.Fatal("grouped crown has incorrect centre or radius")
	}
}
