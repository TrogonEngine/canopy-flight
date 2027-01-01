package main

import (
	"slices"
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/null"
)

func TestRidgeReuseMatchesFreshGeometry(t *testing.T) {
	free := make(chan ridgeStorage, 1)
	a := atlas{route: course(startLat, startLon, 8), offline: true, recycled: free}
	build := func(i int64) *grove {
		g := &grove{number: i}
		if err := a.mountains(g, float64(i*strip)); err != nil {
			t.Fatal(err)
		}
		var err error
		g.stands, err = a.distantForest(g, 17, nursery{stand: 3, canopyMat: [2]gfx.MaterialID{5, 6}})
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	first, fresh := build(0), build(16)
	if cap(first.stands) != 23736 {
		t.Fatalf("unexpected stand capacity %d", cap(first.stands))
	}
	free <- ridgeStorage{mesh: first.horizon, trees: first.stands[:0]}
	next := build(16)
	if first.horizon != next.horizon || &first.stands[0] != &next.stands[0] {
		t.Fatal("did not recycle both buffers")
	}
	if !slices.Equal(next.horizon.Vertices, fresh.horizon.Vertices) ||
		!slices.Equal(next.horizon.Indices, fresh.horizon.Indices) ||
		!slices.Equal(next.stands, fresh.stands) || next.seascape != fresh.seascape {
		t.Fatal("recycled horizon differs from fresh geometry")
	}
	queued := build(24)
	if queued.horizon == next.horizon || &queued.stands[0] == &next.stands[0] {
		t.Fatal("two queued horizons share storage")
	}
}

func TestRidgeStorageWaitsForLastBatch(t *testing.T) {
	dev := null.New(null.Config{})
	defer dev.Close()
	r, err := render.New(dev, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	v, err := newView(r, options{lat: startLat, lon: startLon, bearing: 8, seed: 17, offline: true})
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	s := &v.stream
	if err := s.load(v, strip, true); err != nil {
		t.Fatal(err)
	}
	reg := &s.active[len(s.active)-1]
	returned := make(chan ridgeStorage, 1)
	reg.recycle = returned
	if reg.storage.mesh == nil || len(reg.stands) <= 512 {
		t.Fatal("missing prefetched ridge")
	}
	start := &reg.stands[0]
	if err := reg.prepareStands(r, 512); err != nil {
		t.Fatal(err)
	}
	if len(returned) != 0 {
		t.Fatal("returned storage while a batch is still pending")
	}
	if err := reg.prepareStands(r, len(reg.stands)); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-returned:
		if got.mesh == nil || &got.trees[:1][0] != start || reg.storage.mesh != nil || reg.stands != nil {
			t.Fatal("lost original storage or kept an alias after transfer")
		}
	default:
		t.Fatal("completed storage not returned")
	}
}
