package main

import (
	"os"
	"testing"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
	"github.com/trogonengine/render/wgpu"
)

// BenchmarkFlightFrame includes the renderer and a synchronous readback.
// Reuse a warmed scene to exclude shader compilation, disk I/O and PNG encoding.
func BenchmarkFlightFrame(b *testing.B) {
	backend := gfx.Backend(os.Getenv("GOD3_GFX_BACKEND"))
	if backend == "" {
		backend = gfx.BackendSoftware
	}
	dev, err := wgpu.Open(wgpu.Config{Backend: backend})
	if err != nil {
		b.Fatal(err)
	}
	defer dev.Close()
	o := options{
		lat: startLat, lon: startLon, bearing: 8, seed: 17, birds: 135, offline: true,
		aa: os.Getenv("CANOPY_AA"), fast: os.Getenv("CANOPY_FAST") == "1",
		fullAir:     os.Getenv("CANOPY_FULL_AIR") == "1",
		noCoverage:  os.Getenv("CANOPY_NO_COVERAGE") == "1",
		noSampleAir: os.Getenv("CANOPY_NO_SAMPLE_AIR") == "1",
		noAirFilter: os.Getenv("CANOPY_NO_AIR_FILTER") == "1",
	}
	r, err := render.New(dev, o.rendererConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	const w, h = 960, 540
	v, err := newView(r, o)
	if err != nil {
		b.Fatal(err)
	}
	defer v.stream.close()
	if err := r.PrewarmBuiltins(); err != nil {
		b.Fatal(err)
	}
	var p gfx.FramePacket
	pixels := make([]byte, w*h*4)
	for _, scene := range []struct {
		name    string
		seconds float64
	}{{"Forest", 2}, {"Ridge", 9}} {
		o.seconds, o.start = scene.seconds, scene.seconds*9
		f := initial(o)
		if err := v.stream.load(v, f.distance, true); err != nil {
			b.Fatal(err)
		}
		draw := func(b *testing.B, i int) {
			p.Reset()
			p.Frame = uint64(i + 1)
			pose := f
			pose.advance(float32(i%12)/24, 0, 0, false, v.stream.limit())
			if err := v.frame(&p, pose, w, h, gfx.TargetOffscreen); err != nil {
				b.Fatal(err)
			}
			if err := r.Render(&p); err != nil {
				b.Fatal(err)
			}
			if err := r.ReadView(0, pixels); err != nil {
				b.Fatal(err)
			}
		}
		b.Run(scene.name, func(b *testing.B) {
			for i := 0; i < 32; i++ {
				draw(b, i)
				if !r.Settled(0).Incomplete && r.Pipelines().Settled() && i >= 2 {
					break
				}
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				draw(b, i)
			}
			b.StopTimer()
			if r.Stats().Shaders.ErrorDraws != 0 || r.Settled(0).Incomplete {
				b.Fatal("incomplete frame")
			}
		})
	}
}
