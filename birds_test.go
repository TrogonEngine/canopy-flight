package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
	"github.com/trogonengine/render/wgpu"
)

func TestBirdShadowRange(t *testing.T) {
	v := view{plumage: 10, flockMat: 11, material: 12}
	var p gfx.FramePacket
	for _, distance := range []float32{0, 5, 12, 13, 31} {
		p.Reset()
		v.fly(&p, bird{}, at(v3{0, 0, -distance}), 1, .45, 0, white)
		if len(p.Instances) != 7 {
			t.Fatal("unexpected articulated mesh count", len(p.Instances))
		}
		for _, in := range p.Instances {
			want := v.plumage
			if distance > 12 {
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
	v.fly(&p, v.hero, mgl32.Ident4(), .4, .26, -.55, white)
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
}
