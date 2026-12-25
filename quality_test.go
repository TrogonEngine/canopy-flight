package main

import (
	"testing"

	"github.com/trogonengine/trogon/render"
)

func TestFlightSampling(t *testing.T) {
	for _, tc := range []struct {
		o     options
		aa    render.AntiAliasing
		scale float32
	}{
		{options{}, render.AATemporal4x, 0},
		{options{noCoverage: true}, render.AATemporal4x, 0},
		{options{noSampleAir: true}, render.AATemporal4x, 0},
		{options{aa: "taa"}, render.AATemporal, 0},
		{options{aa: "quality"}, render.AAQuality, 0},
		{options{fast: true}, render.AAFXAA, .75},
		{options{upscale: "temporal"}, render.AATemporal4x, .75},
		{options{upscale: "temporal", aa: "taa"}, render.AATemporal, .75},
		{options{fast: true, aa: "spatial"}, render.AASpatial, .75},
		{options{supersample: true}, render.AAOff, 2},
		{options{supersample: true, aa: "spatial"}, render.AASpatial, 2},
	} {
		cfg := tc.o.rendererConfig()
		if cfg.SampleAtmosphere == tc.o.noSampleAir {
			t.Errorf("%+v got atmosphere sampling %v", tc.o, cfg.SampleAtmosphere)
		}
		if cfg.SampleCoverage != !tc.o.noCoverage {
			t.Errorf("%+v got sample coverage %v", tc.o, cfg.SampleCoverage)
		}
		if cfg.AntiAliasing != tc.aa || cfg.ResolutionScale != tc.scale {
			t.Errorf("%+v got %q at scale %v", tc.o, cfg.AntiAliasing, cfg.ResolutionScale)
		}
	}
	if run(options{fast: true, supersample: true, w: 1, h: 1, frames: 1, fps: 1, offline: true}) == nil {
		t.Fatal("conflicting scene resolution overrides")
	}
}

func TestAtmosphereFilterOptions(t *testing.T) {
	if !(options{}).rendererConfig().TemporalAtmosphere {
		t.Fatal("missing quality fog filter")
	}
	for _, o := range []options{{noAirFilter: true}, {fullAir: true}, {fast: true}, {supersample: true}} {
		if o.rendererConfig().TemporalAtmosphere {
			t.Fatal("unexpected fog history", o)
		}
	}
	v := view{noMotion: true}
	lens := v.flightLens(flight{distance: 1e9 + .25}, 720, 2)
	if lens.MotionBlur != 0 || lens.Origin[2] != -1e9-.25 {
		t.Fatal("fog lost floating origin with motion blur disabled", lens)
	}
}

func TestMotionOptions(t *testing.T) {
	cfg := (options{upscale: "fsr1", lowLatency: true}).rendererConfig()
	if cfg.Upscaler != render.UpscaleFSR1 || cfg.FramesInFlight != 1 {
		t.Fatalf("upscaler %q, frames in flight %d", cfg.Upscaler, cfg.FramesInFlight)
	}
	for _, o := range []options{
		{interpolate: true},
		{interpolate: true, dir: "frames", aa: "spatial"},
		{interpolate: true, dir: "frames", fast: true},
	} {
		if err := run(o); err == nil || err.Error() != "-interpolate requires -output and -aa taa or taa4x" {
			t.Fatalf("interpolation options %+v returned %v", o, err)
		}
	}
}

func TestTemporalUpscaleOptions(t *testing.T) {
	if cfg := (options{upscale: "temporal"}).rendererConfig(); cfg.Upscaler != "" {
		t.Fatalf("spatial upscaler %q on top of temporal reconstruction", cfg.Upscaler)
	}
	for _, o := range []options{{fast: true}, {supersample: true}, {supersample: true, aa: "taa"}, {aa: "quality"}} {
		o.upscale = "temporal"
		if err := run(o); err == nil || err.Error() != "-upscale temporal requires -aa taa or taa4x without -supersample" {
			t.Fatalf("temporal upscaling with %+v returned %v", o, err)
		}
	}
}

func TestToneCurves(t *testing.T) {
	for tone, want := range map[string]render.ToneCurve{"": render.ToneAgX, "agx": render.ToneAgX, "aces": render.ToneACES} {
		if got := (options{tone: tone}).rendererConfig().ToneCurve; got != want {
			t.Errorf("tone %q selects %q", tone, got)
		}
	}
	aces, agx := (&view{}).flightLens(flight{}, 720, 2), (&view{agx: true}).flightLens(flight{}, 720, 2)
	if agx.Contrast <= aces.Contrast || agx.Vibrance <= aces.Vibrance {
		t.Fatalf("AgX lens %+v lacks the grade that offsets its softer curve, ACES has %+v", agx, aces)
	}
	if plain := (&view{agx: true, noGrade: true}).flightLens(flight{}, 720, 2); plain.Contrast != 0 || plain.Vibrance != 0 {
		t.Fatal("-no-grade kept the AgX grade", plain)
	}
}
