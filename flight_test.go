package main

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
	"github.com/trogonengine/render/null"
)

func TestGreatCircle(t *testing.T) {
	r := course(0, 179.999, 90)
	lat, lon := r.location(1000, 0)
	if math.Abs(lat) > 1e-8 || math.Abs(lon-(-180.001+1000/radius*180/math.Pi)) > 1e-8 {
		t.Fatalf("antimeridian crossing: %v %v", lat, lon)
	}
	lat, lon = r.location(2*math.Pi*radius, 0)
	if math.Abs(lat) > 1e-8 || math.Abs(lon-179.999) > 1e-8 {
		t.Fatal("round trip", lat, lon)
	}
	a := atlas{route: course(85, 0, 0), offline: true}
	if _, err := a.height(10000, 0); !errors.Is(err, errCoverage) {
		t.Fatal(err)
	}
}

func TestElevationAndCanopy(t *testing.T) {
	a := atlas{route: course(startLat, startLon, 8), offline: true}
	h, err := a.height(0, 0)
	if err != nil || h < 1020 || h > 1030 {
		t.Fatal(h, err)
	}
	if len(a.cache) != 1 || a.cache[tileKey{1535, 2320}] == nil {
		t.Fatal("wrong starting tile")
	}
	generate := func(i int64, seed uint64) *grove {
		g, err := a.generate(i, landscape(seed), nursery{}, false)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	g, next := generate(1, 17), generate(2, 17)
	if g.samples[4] != next.samples[0] {
		t.Fatal("terrain seam")
	}
	if g.trees != 330 || !slices.Equal(g.near, generate(1, 17).near) {
		t.Fatal("unexpected density or unstable planting")
	}
	other := generate(1, 18)
	if other.samples != g.samples || slices.Equal(other.near, g.near) {
		t.Fatal("seed must change only vegetation")
	}
}

func TestOfflineBoundary(t *testing.T) {
	var s stream
	s.start(&atlas{route: course(0, 0, 0), offline: true}, landscape(1), nursery{}, 0)
	defer s.close()
	if err := s.load(nil, 0, true); !errors.Is(err, errCoverage) {
		t.Fatal(err)
	}
}

func TestStreamingFlight(t *testing.T) {
	dev := null.New(null.Config{Lag: 2})
	defer func() {
		if err := dev.Close(); err != nil {
			t.Error(err)
		}
	}()
	r, err := render.New(dev, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	o := options{lat: startLat, lon: startLon, bearing: 8, seed: 17, birds: 135, offline: true}
	v, err := newView(r, o)
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	if err := r.PrewarmBuiltins(); err != nil {
		t.Fatal(err)
	}
	f := initial(o)
	var p gfx.FramePacket
	for i := range 50 {
		f.distance = float64(i * strip)
		if err := v.stream.load(v, f.distance, true); err != nil {
			t.Fatal(err)
		}
		active := v.stream.active
		if len(active) != ahead+2 || active[0].number != int64(i)-1 || v.stream.limit() <= f.distance || v.stream.horizonBase != int64(i/8*8) {
			t.Fatal("incorrect streaming window", i, len(active), v.stream.horizonBase)
		}
		p.Reset()
		p.Frame = uint64(i + 1)
		if err := v.frame(&p, f, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if len(p.Instances) < 2000 || len(v.friends) != 135 {
			t.Fatal("incomplete frame", i, len(p.Instances))
		}
		if err := r.Render(&p); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDistantGroupingOnlyChangesVisuals(t *testing.T) {
	a := atlas{route: course(startLat, startLon, 8), offline: true}
	plants := nursery{simple: 3, palmFar: 4, distantTrunk: 5, broad: 6}
	before, err := a.generate(1, landscape(17), plants, false)
	if err != nil {
		t.Fatal(err)
	}
	plants.groupDistant = true
	after, err := a.generate(1, landscape(17), plants, false)
	if err != nil {
		t.Fatal(err)
	}
	if before.trees != after.trees || before.samples != after.samples || !slices.Equal(before.near, after.near) || !slices.Equal(before.far, after.far) {
		t.Fatal("grouping changed the forest or terrain")
	}
	if len(before.grouped) != 0 || len(after.grouped) == 0 || len(after.grouped) >= after.trees {
		t.Fatal("unexpected crown count", after.trees, len(after.grouped))
	}
}

func TestCoastalFlight(t *testing.T) {
	dev := null.New(null.Config{Lag: 2})
	defer func() {
		if err := dev.Close(); err != nil {
			t.Error(err)
		}
	}()
	r, err := render.New(dev, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	o := options{lat: coastLat, lon: coastLon, bearing: coastHeading, seed: 17, birds: 135, offline: true}
	v, err := newView(r, o)
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	s := &v.stream
	if !s.hasSea || s.shelf == nil || len(s.stands) == 0 || s.ground(0, 0) >= 0 || s.ground(-65, 0) <= 0 {
		t.Fatal("expected a wooded beach and offshore starting point")
	}
	if s.ground(0, 0) != s.shelf.bed(0, 0) {
		t.Fatal("shore samples disagree")
	}
	if err := r.PrewarmBuiltins(); err != nil {
		t.Fatal(err)
	}
	var p gfx.FramePacket
	f := initial(o)
	for i := range 10 {
		f.distance = float64(i * strip)
		if err := s.load(v, f.distance, true); err != nil {
			t.Fatal(err)
		}
		if float64((s.active[len(s.active)-1].number+1)*strip)-s.limit() <= 185 {
			t.Fatal("next strip may appear inside the draw distance")
		}
		v.noFog, v.noAO = i%2 == 1, i%3 == 1
		p.Reset()
		p.Frame = uint64(i + 1)
		if err := v.frame(&p, f, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if v.sea == nil || (p.Environment.Fog.Density == 0) != v.noFog || p.Environment.NoAO != v.noAO {
			t.Fatal("ocean or independent effect switches missing")
		}
		if err := r.Render(&p); err != nil {
			t.Fatal(err)
		}
	}
	if s.horizonBase != 8 || len(s.stands) == 0 {
		t.Fatal("failed to refresh coastal horizon")
	}
}
