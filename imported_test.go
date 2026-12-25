package main

import (
	"slices"
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
)

func TestTreeFiles(t *testing.T) {
	for _, name := range treeNames {
		b, err := treeFiles.ReadFile("trees/" + name + ".mesh")
		if err != nil {
			t.Fatal(err)
		}
		trunk, crown, distant, err := decodeTree(name, b)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, _, err = decodeTree(name, b[:len(b)-1]); err == nil {
			t.Fatal("accepted a truncated tree", name)
		}
		if len(crown.Indices) != 64*3*8*3 || len(trunk.Indices)+len(crown.Indices) > 3000*3 || len(distant.Indices) != 18 {
			t.Fatal("tree exceeded detail budget", name)
		}
		for _, g := range []*geometry{trunk, crown, distant} {
			for _, idx := range g.Indices {
				if int(idx) >= len(g.Vertices)/12 {
					t.Fatal("bad index", name, idx)
				}
			}
			for i := 0; i < len(g.Vertices); i += 12 {
				p := g.Vertices[i : i+12]
				if !(abs((v3{p[3], p[4], p[5]}).Len()-1) < .001 && p[6] >= 0 && p[6] <= 1 && p[7] >= 0 && p[7] <= 1) {
					t.Fatal("bad normal or UV", name, p)
				}
			}
		}
	}
}

func TestAdditionalTrees(t *testing.T) {
	a := atlas{route: course(startLat, startLon, 8), offline: true}
	n := nursery{simple: 3, palmFar: 4, distantTrunk: 5, broad: 6, groupDistant: true}
	generate := func() *grove {
		g, err := a.generate(1, landscape(17), n, false)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	base := generate()
	var trees [4]forestTree
	for i := range trees {
		id := gfx.MeshID(100 + 3*i)
		trees[i] = forestTree{id, id + 1, id + 2, 10, 11}
	}
	n.imports = &trees
	g, next := generate(), generate()
	if g.samples != base.samples || g.trees != base.trees+24 || !slices.Equal(g.near, next.near) || !slices.Equal(g.far, next.far) {
		t.Fatal("unstable extra planting or changed terrain")
	}
	for _, tree := range trees {
		count := 0
		for j, obj := range g.near {
			if obj.Mesh != tree.trunk {
				continue
			}
			count++
			crown := g.near[j+1]
			if crown.Mesh != tree.crown || crown.Transform != obj.Transform {
				t.Fatal("detached crown")
			}
			crown.Mesh = tree.far
			if !slices.Contains(g.far, crown) || !slices.Contains(g.grouped, crown) {
				t.Fatal("tree lost at a detail transition")
			}
		}
		if count == 0 {
			t.Fatal("tree missing", tree)
		}
		t.Logf("%d placements of mesh %d", count, tree.trunk)
	}
	n.imports = nil
	if again := generate(); !slices.Equal(again.near, base.near) || !slices.Equal(again.far, base.far) {
		t.Fatal("disabled imports changed the base forest")
	}
}
