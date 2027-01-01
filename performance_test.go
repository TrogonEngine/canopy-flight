package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/wgpu"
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
		upscale: os.Getenv("CANOPY_UPSCALE"), tone: os.Getenv("CANOPY_TONE"),
		fullAir:     os.Getenv("CANOPY_FULL_AIR") == "1",
		noCoverage:  os.Getenv("CANOPY_NO_COVERAGE") == "1",
		noSampleAir: os.Getenv("CANOPY_NO_SAMPLE_AIR") == "1",
		noAirFilter: os.Getenv("CANOPY_NO_AIR_FILTER") == "1",
	}
	if os.Getenv("CANOPY_RAIN") == "1" {
		o.rain = 1
	}
	r, err := render.New(dev, o.rendererConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()
	w, h := uint32(960), uint32(540)
	if os.Getenv("CANOPY_1080P") == "1" {
		w, h = 1920, 1080
	}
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

// BenchmarkMurmurationGPU times complete warmed frames, including the
// synchronization and readback that prevent timing just queue submission.
func BenchmarkMurmurationGPU(b *testing.B) {
	dev, err := wgpu.Open(wgpu.Config{Backend: gfx.Backend(os.Getenv("GOD3_GFX_BACKEND")), NoFallback: true})
	if err != nil {
		b.Fatal(err)
	}
	defer dev.Close()
	caps := dev.Caps()
	if caps.Backend == gfx.BackendSoftware || caps.DeviceType == gfx.DeviceCPU || caps.DeviceType == gfx.DeviceNone {
		b.Fatalf("requires a GPU, got %s %s", caps.Backend, caps.Adapter)
	}
	b.Logf("%s / %s", caps.Adapter, caps.Backend)
	for _, count := range []int{0, 10000, 100000, 500000, maxMurmuration} {
		b.Run(fmt.Sprintf("%d_birds", count), func(b *testing.B) {
			o := options{lat: startLat, lon: startLon, bearing: 8, seed: 17, offline: true, swarm: count, fast: os.Getenv("CANOPY_FAST") == "1", aa: os.Getenv("CANOPY_AA")}
			cfg := o.rendererConfig()
			cfg.GPUShadowCulling = os.Getenv("CANOPY_CPU_CASTERS") != "1"
			r, err := render.New(dev, cfg)
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			v, err := newView(r, o)
			if err != nil {
				b.Fatal(err)
			}
			defer v.stream.close()
			if err := r.PrewarmBuiltins(); err != nil {
				b.Fatal(err)
			}
			const w, h = 1280, 720
			pixels := make([]byte, w*h*4)
			var p gfx.FramePacket
			pose := initial(o)
			pose.swarming, pose.alt = true, 46 // identical view even in the zero-bird control
			draw := func(i int) {
				p.Reset()
				p.Frame = uint64(i + 1)
				f := pose
				f.clock = float64(i) / 60
				if err := v.frame(&p, f, w, h, gfx.TargetOffscreen); err != nil {
					b.Fatal(err)
				}
				if err := r.Render(&p); err != nil {
					b.Fatal(err)
				}
				if err := r.ReadView(0, pixels); err != nil {
					b.Fatal(err)
				}
			}
			warm := 0
			for ; warm < 32; warm++ {
				draw(warm)
				if warm >= 3 && !r.Settled(0).Incomplete && r.Pipelines().Settled() {
					break
				}
			}
			if warm == 32 {
				b.Fatal("renderer did not settle")
			}
			before := r.Stats()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				draw(warm + 1 + i)
			}
			b.StopTimer()
			stats := r.Stats()
			if stats.Shaders.ErrorDraws != 0 || r.Settled(0).Incomplete || stats.Morphs.Overflow != 0 || stats.Morphs.Instances != len(v.swarm.chunks) {
				b.Fatalf("incomplete frame, morphs %+v, expected %d chunks", stats.Morphs, len(v.swarm.chunks))
			}
			b.ReportMetric(float64(r.GPUShadowStats().Candidates), "GPU-casters/frame")
			b.ReportMetric(float64(b.Elapsed())/float64(time.Millisecond)/float64(b.N), "ms/frame")
			b.ReportMetric(float64(stats.Draws-before.Draws)/float64(b.N), "draws/frame")
			b.ReportMetric(float64(stats.Morphs.Instances), "chunks/frame")
		})
	}
}
