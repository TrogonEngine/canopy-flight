package main

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/null"
)

func TestLongFlightClock(t *testing.T) {
	const start = 1 << 20
	f := initial(options{seconds: start})
	f.advance(1.0/30, 0, 0, false, 100)
	if math.Abs(f.clock-start-1.0/30) > 1e-8 || f.distance <= 0 {
		t.Fatalf("clock %v and distance %v must both advance", f.clock, f.distance)
	}
	if cruise(f.clock, false) != cruise(math.Mod(f.clock, 23), false) {
		t.Fatal("lost cruise phase precision")
	}
}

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
		if len(active) != 14 || active[0].number != int64(i)-6 || v.stream.limit() <= f.distance || v.stream.horizonBase != int64(i/8*8) {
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
		var stands int
		for _, in := range p.Instances {
			if in.Mesh != v.trees.stand {
				continue
			}
			stands++
			if in.Color[3] != 1 {
				t.Fatal("travel distance changed alpha in the foliage depth pass", i, in.Color)
			}
		}
		if stands == 0 {
			t.Fatal("missing hillside forest", i)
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
	o := options{lat: coastLat, lon: coastLon, bearing: coastHeading, seed: 17, birds: 135, offline: true, cloudShadows: true}
	v, err := newView(r, o)
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	s := &v.stream
	if !s.hasSea || s.shelf == nil || s.stands == nil || s.ground(0, 0) >= 0 || s.ground(-65, 0) <= 0 {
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
		v.noFog, v.noAO, v.noHaze = i%2 == 1, i%3 == 1, i%4 >= 2
		v.noClouds, v.noShadows = i%4 == 1, i%4 == 2
		p.Reset()
		p.Frame = uint64(i + 1)
		if err := v.frame(&p, f, 640, 360, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		if (p.Environment.Daylight.Haze == 0) != v.noHaze || !v.noFog && p.Environment.Fog.BaseHeight != 1.6 {
			t.Fatal("coastal mist height or haze toggle")
		}
		if v.sea == nil || (p.Environment.Fog.Density == 0) != v.noFog || p.Environment.NoAO != v.noAO {
			t.Fatal("ocean or independent effect switches missing")
		}
		if (p.Environment.Clouds.ShadowStrength > 0) != (!v.noClouds && !v.noShadows) {
			t.Fatal("cloud shadow switch ignored", i)
		}
		if err := r.Render(&p); err != nil {
			t.Fatal(err)
		}
	}
	if s.horizonBase != 8 || s.stands == nil {
		t.Fatal("failed to refresh coastal horizon")
	}
}

func TestMountainRelief(t *testing.T) {
	a := atlas{route: course(startLat, startLon, 8), offline: true}
	if a.relief(80, 0, 1100) != 0 || a.relief(-720, 0, 3) != 0 {
		t.Fatal("relief changed measured corridor or coast")
	}
	g := &grove{}
	if err := a.mountains(g, 0); err != nil {
		t.Fatal(err)
	}
	var high, low float32 = 0, 1e5
	var steep int
	for i := 0; i < len(g.horizon.Vertices); i += 12 {
		v := g.horizon.Vertices[i:]
		n := v3{v[3], v[4], v[5]}
		if !(abs(n.Len()-1) < 1e-4) || n[1] <= 0 {
			t.Fatal("invalid mountain normal")
		}
		if n[1] < .75 {
			steep++
		}
		high, low = max(high, v[1]), min(low, v[1])
	}
	if high-low < 200 || steep < 200 {
		t.Fatal("missing elevation or slope variety", high, low, steep)
	}
	next := &grove{}
	if err := a.mountains(next, 8*strip); err != nil {
		t.Fatal(err)
	}
	const row = ridgeWidth * 12
	const shift = (8 * strip / ridgeStep) * row
	for i := row; i < len(g.horizon.Vertices)-shift-row; i += 12 {
		a, b := g.horizon.Vertices[i+shift:], next.horizon.Vertices[i:]
		if a[7] != b[7] || abs(a[1]-b[1]) > .1 {
			t.Fatal("moving ridge after a window shift")
		}
	}
	a.measured = true
	if a.relief(450, 200, 1123) != 0 {
		t.Fatal("measured terrain still displaced")
	}
}

func TestDistantForestStable(t *testing.T) {
	a := atlas{route: course(startLat, startLon, 8), offline: true}
	p := nursery{stand: 3, canopyMat: [2]gfx.MaterialID{5, 6}}
	first, next := &grove{}, &grove{number: 8}
	if err := a.mountains(first, 0); err != nil {
		t.Fatal(err)
	}
	if err := a.mountains(next, 8*strip); err != nil {
		t.Fatal(err)
	}
	one, err := a.distantForest(first, 17, p)
	if err != nil {
		t.Fatal(err)
	}
	two, err := a.distantForest(next, 17, p)
	if err != nil {
		t.Fatal(err)
	}
	// Check the left slope against the indexed triangle planes, including
	// negative coordinates and both sides of the diagonal.
	positions := map[[2]float32]gfx.Instance{}
	variants := map[gfx.MaterialID]int{}
	var halves [2]int
	m := first.horizon
	point := func(i uint32) v3 {
		v := m.Vertices[i*12:]
		return v3{v[0], v[1], v[2]}
	}
	for _, in := range one {
		root := in.Transform.Col(3).Vec3()
		positions[[2]float32{root[0], root[2]}] = in
		if root[0] > -86 {
			continue
		}
		variants[in.Material]++
		u, w := float64(root[0])/ridgeStep, -float64(root[2])/ridgeStep
		i, j := math.Floor(u), math.Floor(w)
		half := 0
		if w-j > u-i {
			half = 1
		}
		halves[half]++
		k := ((int(j)+ridgeBehind)*(ridgeWidth-1)+int(i)+ridgeWidth/2)*6 + 3*half
		tri := m.Indices[k : k+3]
		a, b, c := point(tri[0]), point(tri[1]), point(tri[2])
		normal := b.Sub(a).Cross(c.Sub(a)).Normalize()
		if gap := abs(normal.Dot(root.Sub(a))); gap > .001 || normal[1] < .58 {
			t.Fatalf("tree off the slope at %v, gap %.5f, normal %v", root, gap, normal)
		}
	}
	if min(halves[0], halves[1], variants[5], variants[6]) < 500 {
		t.Fatal("missing hillside coverage", halves, variants)
	}
	checked := 0
	for _, in := range two {
		if in.Transform[14] < -690 {
			continue
		}
		prev, ok := positions[[2]float32{in.Transform[12], in.Transform[14] - 256}]
		prev.Transform[14] += 256
		if !ok || prev.Transform != in.Transform || prev.Color != in.Color || prev.Material != in.Material {
			t.Fatal("changed stand at horizon transition")
		}
		checked++
	}
	if checked < 100 {
		t.Fatal("insufficient forest coverage")
	}
}

// The side camera sees past the flight origin. In the original profile
// clip the previous beach strip and its palms disappeared between frames
// 40 and 41, when the strip origin passed 48 m behind the bird.
func TestProfileShoreline(t *testing.T) {
	dev := null.New(null.Config{})
	defer dev.Close()
	r, err := render.New(dev, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	o := options{lat: coastLat, lon: coastLon, bearing: coastHeading, seed: 17, offline: true, profile: true}
	v, err := newView(r, o)
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	s := &v.stream
	var p gfx.FramePacket
	f := initial(o)
	for _, distance := range []float64{15.9, 16.275, 18.525, 31.99, 32, 32.01, 255.99, 256, 256.01} {
		f.distance = distance
		f.clock = float64(distance) / 9
		if err := s.load(v, distance, true); err != nil {
			t.Fatal(err)
		}
		p.Reset()
		if err := v.frame(&p, f, 1280, 720, gfx.TargetOffscreen); err != nil {
			t.Fatal(err)
		}
		var palms int
		drawn := map[gfx.MeshID]bool{}
		for _, in := range p.Instances {
			drawn[in.Mesh] = true
			if in.Mesh == v.trees.palmTrunk && in.Transform[14] > float32(distance) && in.Transform[14] < float32(distance+strip) {
				palms++
			}
		}
		if distance < 32 && palms == 0 {
			t.Errorf("no palms behind profile camera at %.3f m", distance)
		}
		for back := 0; back <= 160; back += 8 {
			at := distance - float64(back)
			n := int64(math.Floor(at / strip))
			k := n - s.active[0].number
			if k < 0 || k >= int64(len(s.active)) || !drawn[s.active[k].groundID] {
				t.Fatalf("missing shore %d m behind camera at %.3f m", back, distance)
			}
			z := float32(at - float64(s.horizonBase*strip))
			if abs(s.shelf.bed(-48, z)-s.ground(-48, at)) > .001 {
				t.Fatalf("surf and terrain disagree at %.3f m", at)
			}
		}
	}
}

func TestIncrementalForest(t *testing.T) {
	dev := null.New(null.Config{})
	defer dev.Close()
	r, err := render.New(dev, config())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	o := options{lat: startLat, lon: startLon, bearing: 8, seed: 17, offline: true}
	v, err := newView(r, o)
	if err != nil {
		t.Fatal(err)
	}
	defer v.stream.close()
	s := &v.stream
	if err := s.load(v, strip, true); err != nil {
		t.Fatal(err)
	}
	next := &s.active[len(s.active)-1]
	n := len(next.stands)
	if n <= 512 || next.number != 8 {
		t.Fatal("expected the next wooded horizon")
	}
	for len(next.stands) > 0 {
		if err := next.prepareStands(r, min(512, len(next.stands))); err != nil {
			t.Fatal(err)
		}
	}
	if s.horizonBase != 0 || len(s.stands) != 1 {
		t.Fatal("prefetch replaced the visible horizon")
	}
	if err := s.load(v, 8*strip, true); err != nil {
		t.Fatal(err)
	}
	if s.horizonBase != 8 || len(s.stands) != (n+511)/512 {
		t.Fatal("lost forest chunks during the horizon swap")
	}
}
