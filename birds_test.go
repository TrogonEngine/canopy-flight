package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/wgpu"
)

func TestBirdShadowRange(t *testing.T) {
	v := view{plumage: 10, flockMat: 11, material: 12}
	var p gfx.FramePacket
	for _, distance := range []float32{0, 5, 12, 13, 31, 32, 33, 58, 59} {
		p.Reset()
		v.fly(&p, 0, bird{}, at(v3{0, 0, -distance}), 1, .45, 0, white)
		if len(p.Instances) != 7 {
			t.Fatal("unexpected articulated mesh count", len(p.Instances))
		}
		for _, in := range p.Instances {
			want := v.plumage
			if distance > 58 {
				want = v.flockMat
			}
			if in.Material != want {
				t.Fatalf("wrong material at %g m", distance)
			}
		}
	}
}

// A fixed pose against a black background isolates lighting on the bird.
// The same test runs on the software and Vulkan backends.
func TestPlumageLight(t *testing.T) {
	backend := gfx.Backend(os.Getenv("GOD3_GFX_BACKEND"))
	if backend == "" {
		backend = gfx.BackendSoftware
	}
	dev, err := wgpu.Open(wgpu.Config{Backend: backend})
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	cfg := config()
	cfg.ShadowSize = 128
	cfg.NoBackgroundPrewarm = true
	renderer, err := render.New(dev, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	v := view{r: renderer}
	if err := v.setupBirds(); err != nil {
		t.Fatal(err)
	}
	if err := renderer.PrewarmBuiltins(); err != nil {
		t.Fatal(err)
	}
	const w, h = 96, 64
	p := gfx.FramePacket{
		Views:       []gfx.View{{Width: w, Height: h, View: mgl32.LookAtV(v3{1.5, 2.4, 2.3}, v3{0, 0, .12}, up), Proj: gfx.PerspectiveReverseZ(.70, 1.5, .05), Target: gfx.TargetOffscreen}},
		Environment: gfx.Environment{NoAO: true, NoBloom: true},
		Sun:         gfx.DirectionalLight{Ambient: .13, Direction: v3{0, -1, .1}},
	}
	v.fly(&p, 0, v.hero, mgl32.Ident4(), .4, .26, -.55, white)
	draw := func() []byte {
		t.Helper()
		pixels := make([]byte, w*h*4)
		for range 32 {
			p.Frame++
			if err := renderer.Render(&p); err != nil {
				t.Fatal(err)
			}
			if err := renderer.ReadView(0, pixels); err != nil {
				t.Fatal(err)
			}
			if !renderer.Settled(0).Incomplete && renderer.Pipelines().Settled() {
				if renderer.Stats().Shaders.ErrorDraws != 0 {
					t.Fatal("error material substituted for bird")
				}
				return pixels
			}
		}
		t.Fatal("bird shader did not settle")
		return nil
	}
	energy := func(pix []byte) int {
		sum := 0
		for k := 0; k < len(pix); k += 4 {
			sum += int(pix[k]) + int(pix[k+1]) + int(pix[k+2])
		}
		return sum
	}
	dark := draw()
	p.Sun.Color = white
	sunlit := draw()
	if energy(sunlit) <= energy(dark)+w*h {
		t.Fatal("wings did not respond to direct light")
	}
	p.Sun.Direction = v3{.8, -.1, -.4}
	if bytes.Equal(sunlit, draw()) {
		t.Fatal("moving the light did not change the highlights")
	}
	p.Sun.Shadows = true
	p.Sun.ShadowDistance = 8
	p.Environment.NoContactShadows = true
	cast := draw()
	for i := range p.Instances {
		p.Instances[i].Material = v.flockMat
	}
	if energy(cast) >= energy(draw()) {
		t.Fatal("near bird failed to cast a shadow on its own feathers")
	}

	// Aim straight down with the bird left of centre. Its shadow is
	// displaced to the right by the sun, clear of any self-shadowing.
	ocean, err := renderer.NewOcean(render.OceanConfig{Grid: 48, Radius: 64, Amplitude: .05})
	if err != nil {
		t.Fatal(err)
	}
	defer ocean.Close()
	p.Views[0].View = mgl32.LookAtV(v3{0, 7, 0}, v3{}, v3{0, 0, -1})
	p.Sun.Direction = v3{1, -1, 0}
	p.Sun.ShadowDistance = 12
	p.Instances = nil
	v.fly(&p, 0, v.hero, at(v3{-1.4, 3, 0}), 0, .05, 0, white)
	count := len(p.Instances)
	if err := ocean.Append(&p, render.OceanFrame{}); err != nil {
		t.Fatal(err)
	}
	shadow := draw()
	for i := range count {
		p.Instances[i].Material = v.flockMat
	}
	clear := draw()
	darker := 0
	for y := 0; y < h; y++ {
		for x := w/2 + 3; x < w; x++ {
			k := (y*w + x) * 4
			if energy(shadow[k:k+4])+8 < energy(clear[k:k+4]) {
				darker++
			}
		}
	}
	if darker < 12 {
		t.Fatalf("missing wing shadow on water, %d darkened pixels", darker)
	}

	// An overhead bank is behind the camera. Only its shadow should
	// reach the bird and water. Isolate each receiver in turn.
	scene := p.Instances
	p.Instances = scene[count:]
	sunnyWater := draw()
	p.Environment.Clouds = gfx.CloudLayer{BaseHeight: 16, Thickness: 8, Density: 1, Coverage: 1, ShadowStrength: 1}
	if energy(draw()) >= energy(sunnyWater) {
		t.Fatal("cloud bank did not shade the ocean")
	}
	p.Instances = scene[:count]
	shadedBird := draw()
	p.Environment.Clouds.ShadowStrength = 0
	if energy(shadedBird) >= energy(draw()) {
		t.Fatal("cloud bank did not shade the plumage")
	}
}

// A forked tail must be longest at the outer pair, unlike the rounded
// fan. Verify the actual flight meshes, including indices on mirrored wings.
func TestBirdProfiles(t *testing.T) {
	for variant := range 3 {
		wing, tips, tail := shape("wing", animal), shape("hand", animal), shape("tail", animal)
		companionFeathers(wing, tips, tail, variant)
		body := shape("body", animal)
		torso(body, false)
		checkBirdMeshes(t, wing, tips, tail, body)
		var outside, middle float32
		for i := 0; i < len(tail.Vertices); i += 12 {
			a := tail.Vertices[i:]
			if a[11] != 1 || a[7] != 0 {
				continue
			}
			if abs(a[0]) > .13 {
				outside = max(outside, a[2])
			}
			if abs(a[0]) < .01 {
				middle = max(middle, a[2])
			}
		}
		if middle == 0 || outside == 0 || (outside > middle) != (variant == 1) {
			t.Fatal("wrong tail silhouette", variant, outside, middle)
		}
	}
}

func checkBirdMeshes(t *testing.T, parts ...*geometry) {
	t.Helper()
	for _, g := range parts {
		if len(g.Indices) == 0 || len(g.Indices)%3 != 0 {
			t.Fatal("incomplete mesh", g.Label)
		}
		for _, i := range g.Indices {
			if int(i) >= len(g.Vertices)/12 {
				t.Fatal("bad index", i)
			}
		}
		for i := 0; i < len(g.Vertices); i += 12 {
			pos := v3(g.Vertices[i : i+3])
			if !(pos.LenSqr() < 4) {
				t.Fatalf("%s has an invalid vertex %v", g.Label, pos)
			}
			n := v3(g.Vertices[i+3 : i+6])
			if !(abs(1-n.Len()) < .001) {
				t.Fatal("invalid normal", n)
			}
		}
	}

}

func TestTrogonMeshes(t *testing.T) {
	head, body, tail := shape("head", animal), shape("body", animal), shape("tail", animal)
	wing, tips := shape("wing", animal), shape("hand", animal)
	torso(body, true)
	trogonHead(head)
	trogonTail(tail)
	trogonWing(wing, tips)
	checkBirdMeshes(t, head, body, tail, wing, tips)
	tris := (len(head.Indices) + len(body.Indices) + len(tail.Indices) + 2*(len(wing.Indices)+len(tips.Indices))) / 3
	t.Logf("%d triangles including mirrored wing and reversed feather faces", tris)
}

func TestTrogonWingbeat(t *testing.T) {
	v := view{hero: bird{body: 1, head: 2, tail: 3, arm: 4, hand: 5}}
	var p gfx.FramePacket
	var reach [2]float32
	for i := range 24 {
		p.Reset()
		v.fly(&p, 0, v.hero, mgl32.Ident4(), float32(i)*tau/24, .65, 0, white)
		var left, right v3
		for _, in := range p.Instances {
			if in.Mesh != v.hero.hand {
				continue
			}
			tip := in.Transform.Mul4x1(v4{.677, -.012, .141, 1}).Vec3()
			if tip[0] < 0 {
				left = tip
			} else {
				right = tip
			}
		}
		if !(right[0] > .5) || !(right.Sub(v3{-left[0], left[1], left[2]}).Len() < 1e-5) {
			t.Fatalf("unbalanced wingtips at step %d: %v and %v", i, left, right)
		}
		if i%12 == 0 {
			reach[i/12] = right[0]
		}
	}
	if reach[0] >= reach[1] {
		t.Fatal("wing did not fold on recovery", reach)
	}
}

func TestBirdMotionSlots(t *testing.T) {
	var v view
	for _, phase := range []float32{0, 2} {
		var frame gfx.FramePacket
		for id := range uint64(3) {
			v.fly(&frame, id, v.hero, mgl32.Ident4(), phase, .4, 0, white)
		}
		if len(frame.Instances) != 21 {
			t.Fatal("expected seven articulated parts per bird")
		}
		for i, part := range frame.Instances {
			want := uint64(8*(i/7) + i%7 + 1)
			if part.MotionID != want {
				t.Fatalf("motion ID for part %d = %d, want %d", i, part.MotionID, want)
			}
		}
	}
}
