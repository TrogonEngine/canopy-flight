package main

import (
	"testing"

	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/null"
)

func TestHorizonUpload(t *testing.T) {
	d := null.New(null.Config{})
	defer d.Close()
	r, err := render.New(d, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, urgent := range []bool{false, true} {
		mesh := shape("ridge", mountain)
		mesh.Vertices = make([]float32, 12*12000)
		mesh.Indices = []uint32{0, 1, 2}
		g := region{grove: &grove{horizon: mesh}}
		if err := g.stepHorizon(r, false); err != nil {
			t.Fatal(err)
		}
		if g.horizon != nil || g.upload == nil || g.horizonID != 0 {
			t.Fatal("expected an unpublished upload")
		}
		if err := g.stepHorizon(r, urgent); err != nil {
			t.Fatal(err)
		}
		if !urgent {
			if g.horizonID != 0 {
				t.Fatal("exceeded transfer budget")
			}
			if err := g.stepHorizon(r, false); err != nil {
				t.Fatal(err)
			}
		}
		if g.upload != nil || g.horizonID == 0 {
			t.Fatal("missing completed horizon")
		}
		if err := r.DestroyMesh(g.horizonID); err != nil {
			t.Fatal(err)
		}
	}
}
