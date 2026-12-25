package main

import (
	"math"
	"testing"
	"time"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

func TestDayIsContinuous(t *testing.T) {
	w := render.HumidAtmosphere(1033)
	day := daylight{sun: sunDirection, colour: white, ambient: .2, fill: 1, disc: w.Daylight.SunRadius,
		zenith: w.Sky.Zenith, horizon: w.Sky.Horizon, fog: w.Fog.Color, shafts: 1, exposure: 1, haze: w.Daylight.Haze}
	if got := day.at(authoredHour, false); got.sun.Sub(sunDirection.Normalize()).Len() > 1e-5 || got.colour != white || got.zenith != day.zenith || got.fill != 1 {
		t.Fatalf("the authored hour changed the light: %+v", got)
	}
	last := day.at(0, false)
	for h := .01; h <= 24.001; h += .01 {
		d := day.at(h, false)
		if math.Abs(float64(d.sun.Len()-1)) > 1e-4 || d.sun[1] >= 0 {
			t.Fatalf("light comes from below the horizon at %.2f: %v", h, d.sun)
		}
		for _, jump := range []float32{d.colour.Sub(last.colour).Len(), d.horizon.Sub(last.horizon).Len(), d.fill - last.fill, d.exposure - last.exposure} {
			if abs(jump) > .03 {
				t.Fatalf("light jumps by %v at %.2f", jump, h)
			}
		}
		// Swap the sun for the moon only while neither lights the scene much.
		if turn := d.sun.Sub(last.sun).Len(); turn > .02 {
			t.Fatalf("sun jumps by %v at %.2f", turn, h)
		}
		last = d
	}
}

func TestClimateKeys(t *testing.T) {
	c := newClimate(options{})
	if c.set {
		t.Fatal("authored light replaced without a chosen hour")
	}
	for _, want := range []float64{12.5, 18, 21.5, 30.4, 33} {
		c.nextHour()
		if math.Abs(c.goal-want) > 1e-9 {
			t.Fatalf("time key went to %v, not %v", c.goal, want)
		}
		before := c.hour
		for range 60 * 40 {
			c.advance(1. / 60)
			if c.hour < before || c.hour > c.goal {
				t.Fatal("time ran backwards or past its goal", c.hour)
			}
			before = c.hour
		}
		if c.goal-c.hour > .01 {
			t.Fatal("time never arrived", c.hour, c.goal)
		}
	}
	for _, want := range []float32{.5, 1, 0} {
		c.nextRain()
		for range 60 * 30 {
			c.advance(1. / 60)
		}
		if c.rain != want || c.wet != want {
			t.Fatalf("rain %v and wetness %v, want %v", c.rain, c.wet, want)
		}
	}
	day := newClimate(options{hourSet: true, dayLength: 4 * time.Minute})
	for range 60 * 240 {
		day.advance(1. / 60)
	}
	if math.Abs(day.hour-24) > .05 {
		t.Fatal("a four-minute day took", day.hour, "hours")
	}
}

func TestRainFollowsCamera(t *testing.T) {
	v := &view{climate: climate{rain: 1}}
	var p gfx.FramePacket
	eye := v3{3, 900, 2}
	if err := v.rainfall(&p, flight{clock: 1e6, speed: 9}, eye); err != nil {
		t.Fatal(err)
	}
	if len(p.Billboards) < 1000 {
		t.Fatal("too few drops", len(p.Billboards))
	}
	for _, b := range p.Billboards {
		if d := b.Position.Sub(eye); abs(d[0]) > 9 || abs(d[1]) > 7.1 || d[2] < -20 || d[2] > 2 {
			t.Fatal("drop left the box around the camera", d)
		}
	}
	n := len(p.Billboards)
	v.climate.rain = 0
	if err := v.rainfall(&p, flight{}, eye); err != nil || len(p.Billboards) != n {
		t.Fatal("dry sky added drops", err)
	}
}

func TestWeatherOptions(t *testing.T) {
	base := options{w: 1, h: 1, frames: 1, fps: 1, offline: true}
	for _, change := range []func(*options){
		func(o *options) { o.hour = 25 }, func(o *options) { o.hour = math.NaN() },
		func(o *options) { o.rain = 1.1 }, func(o *options) { o.dayLength = time.Second },
	} {
		o := base
		change(&o)
		if err := run(o); err == nil || err.Error() != "-hour must be from 0 to 24, -rain from 0 to 1 and -day-length at least 10s" {
			t.Fatalf("invalid weather returned %v", err)
		}
	}
}

func TestAdaptiveResolution(t *testing.T) {
	if (options{}).rendererConfig().AdaptiveFrameBudget != 0 {
		t.Fatal("captures must keep their resolution")
	}
	if (options{}).windowConfig().AdaptiveFrameBudget != time.Second/60 {
		t.Fatal("window does not adapt to a slow GPU")
	}
	for _, o := range []options{{noAdaptive: true}, {fast: true}, {supersample: true}, {upscale: "fsr1"}, {aa: "quality"}} {
		if o.windowConfig().AdaptiveFrameBudget != 0 {
			t.Fatalf("%+v changes resolution", o)
		}
	}
}
