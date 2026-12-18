package main

import (
	"slices"
	"testing"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
	"github.com/trogonengine/render/null"
)

func TestMurmurationChunks(t *testing.T) {
	d := null.New(null.Config{})
	defer d.Close()
	r, err := render.New(d, render.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, n := range []int{0, 1, 127, 128, 129, 100000, maxMurmuration} {
		v := view{r: r}
		if err := v.setupSwarm(17, n); err != nil {
			t.Fatal(err)
		}
		var p gfx.FramePacket
		v.swarm.appendTo(&p, 0, v3{})
		if len(p.Instances) != (n+birdsPerChunk-1)/birdsPerChunk || len(p.Morphs) > len(p.Instances)*4 {
			t.Fatalf("%d birds in %d chunks with %d morphs", n, len(p.Instances), len(p.Morphs))
		}
		if n == 0 {
			continue
		}
		for i, in := range p.Instances {
			partial := i > 0 && i == len(p.Instances)-1 && n%birdsPerChunk != 0
			if in.Mesh == 0 || (in.Mesh != p.Instances[0].Mesh) != partial || in.Morphs.Count == 0 {
				t.Fatalf("unexpected chunk %d of %d birds", i, n)
			}
		}
		atStart := p.Instances[0]
		startWeights := slices.Clone(p.Morphs)
		p.Reset()
		v.swarm.appendTo(&p, 1.0/60, v3{})
		if p.Instances[0].Transform == atStart.Transform || slices.Equal(p.Morphs, startWeights) {
			t.Fatal("static swarm")
		}
		p.Reset()
		v.swarm.appendTo(&p, 0, v3{})
		if p.Instances[0] != atStart || !slices.Equal(p.Morphs, startWeights) {
			t.Fatal("pose depends on frame history")
		}
		if got := testing.AllocsPerRun(5, func() { p.Reset(); v.swarm.appendTo(&p, 2, v3{}) }); got != 0 {
			t.Fatalf("%d: %v allocations per warm frame", n, got)
		}
	}
}

func TestMurmurationGeometry(t *testing.T) {
	for _, n := range []int{1, 64, birdsPerChunk} {
		g := swarmMesh(rng(17), n)
		if len(g.Vertices) != 11*12*n || len(g.Indices) != 30*n || len(g.Morphs) != 4 {
			t.Fatal("wrong number of birds", n)
		}
		for _, i := range g.Indices {
			if int(i) >= len(g.Vertices)/12 {
				t.Fatal("missing vertex", i)
			}
		}
		for j, m := range g.Morphs {
			want := 11 * n
			if j < 2 {
				want = 6 * n
			}
			if len(m.Vertices) != want || len(m.Position) != want {
				t.Fatal("missing movement", n, j)
			}
		}
	}
}

func TestMurmurationOptions(t *testing.T) {
	for _, n := range []int{-1, maxMurmuration + 1} {
		if err := run(options{swarm: n}); err == nil {
			t.Fatal("accepted", n)
		}
	}
	if (options{}).rendererConfig().GPUShadowCulling {
		t.Fatal("default changed")
	}
	f := initial(options{swarm: 100000})
	f.advance(1, 0, 0, false, 1000)
	if f.alt != 46 || !f.swarming {
		t.Fatal("sky camera dropped into canopy")
	}
}
