package main

import (
	"math"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

// climate holds the player's choice of hour and rain. An unset clock keeps
// the light authored for the starting place.
type climate struct {
	set        bool
	hour, goal float64 // the goal can pass 24, so the sun never runs backwards
	rate       float64 // hours per second of flight
	rain, wet  float32
	rainGoal   float32
}

const authoredHour = 9

// The stops of the time key, in order through a day.
var hourStops = [...]float64{6.4, authoredHour, 12.5, 18, 21.5}

func newClimate(o options) climate {
	c := climate{rain: o.rain, wet: o.rain, rainGoal: o.rain}
	if o.hourSet {
		c.set, c.hour, c.goal = true, o.hour, o.hour
	}
	if o.dayLength > 0 {
		if !c.set {
			c.set, c.hour, c.goal = true, authoredHour, authoredHour
		}
		c.rate = 24 / o.dayLength.Seconds()
	}
	return c
}

func (c *climate) nextHour() {
	if !c.set {
		c.set, c.hour, c.goal = true, authoredHour, authoredHour
	}
	day := 24 * math.Floor(c.goal/24)
	for _, h := range hourStops {
		if day+h > c.goal+.01 {
			c.goal = day + h
			return
		}
	}
	c.goal = day + 24 + hourStops[0]
}

func (c *climate) nextRain() {
	switch {
	case c.rainGoal < .5:
		c.rainGoal = .5
	case c.rainGoal < 1:
		c.rainGoal = 1
	default:
		c.rainGoal = 0
	}
}

func (c *climate) advance(dt float32) {
	step := c.rate * float64(dt)
	c.hour += step
	c.goal += step
	c.hour = min(c.goal, c.hour+float64(dt)*max(.4, 1.2*min(1.5, c.goal-c.hour)))
	approach := func(x, goal, rate float32) float32 { return x + clamp(goal-x, -rate*dt, rate*dt) }
	c.rain = approach(c.rain, c.rainGoal, .22)
	// Leaves take longer to dry than to get wet.
	rate := float32(.35)
	if c.rain < c.wet {
		rate = .05
	}
	c.wet = approach(c.wet, c.rain, rate)
}

// daylight is one hour of the day. Sun is the direction the light travels.
// Shafts scales the sunbeams in the mist, fill the light from the sky.
type daylight struct {
	hour                       float64
	sun, colour                v3
	ambient, fill, night, disc float32
	zenith, horizon, fog       v3
	shafts, exposure, haze     float32
}

func (a daylight) blend(b daylight, t float32) daylight {
	m := func(x, y v3) v3 { return x.Add(y.Sub(x).Mul(t)) }
	f := func(x, y float32) float32 { return mix(x, y, t) }
	return daylight{
		sun: m(a.sun.Normalize(), b.sun.Normalize()).Normalize(), colour: m(a.colour, b.colour),
		ambient: f(a.ambient, b.ambient), fill: f(a.fill, b.fill), night: f(a.night, b.night), disc: f(a.disc, b.disc),
		zenith: m(a.zenith, b.zenith), horizon: m(a.horizon, b.horizon), fog: m(a.fog, b.fog),
		shafts: f(a.shafts, b.shafts), exposure: f(a.exposure, b.exposure), haze: f(a.haze, b.haze),
	}
}

// at samples the day around the authored light, which is its morning.
func (day daylight) at(hour float64, coastal bool) daylight {
	noon := day
	noon.hour, noon.sun, noon.shafts = 12.5, v3{.17, -1, -.38}, .7
	if coastal {
		noon.sun = day.sun
	}
	dawn := daylight{hour: 6.4, sun: v3{-.47, -.15, 1}, colour: v3{1.12, .64, .47}, ambient: .14, fill: .82, disc: .025,
		zenith: v3{.09, .17, .37}, horizon: v3{.86, .47, .36}, fog: v3{.21, .19, .23}, shafts: .5, exposure: 1.05, haze: .0006}
	sunset := daylight{hour: 18, sun: v3{-.47, -.176, 1}, colour: v3{1.04, .58, .32}, ambient: .13, fill: .8, disc: .025,
		zenith: v3{.056, .092, .205}, horizon: v3{.98, .395, .19}, fog: v3{.26, .16, .18}, shafts: .38, exposure: 1, haze: .00048}
	dusk := daylight{hour: 19.4, sun: v3{-.47, -.08, 1}, ambient: .08, fill: .4, night: .55, disc: .02,
		zenith: v3{.025, .035, .1}, horizon: v3{.29, .14, .19}, fog: v3{.075, .07, .12}, exposure: 1.3, haze: .0005}
	night := daylight{hour: 21.5, sun: v3{-.4, -.42, .9}, colour: v3{.2, .3, .5}, ambient: .08, fill: .3, night: 1, disc: .02,
		zenith: v3{.006, .015, .046}, horizon: v3{.035, .066, .13}, fog: v3{.022, .042, .075}, shafts: .11, exposure: 1.5, haze: .0005}
	early := night
	early.hour, early.colour = 4.9, v3{}
	afternoon := day
	afternoon.hour = 15.6
	keys := [...]daylight{early, dawn, day, noon, afternoon, sunset, dusk, night}
	keys[2].hour = authoredHour

	hour -= 24 * math.Floor(hour/24)
	last := keys[len(keys)-1]
	if hour < keys[0].hour || hour >= last.hour {
		if hour < keys[0].hour {
			hour += 24
		}
		return last.blend(keys[0], float32((hour-last.hour)/(24+keys[0].hour-last.hour)))
	}
	i := 1
	for keys[i].hour <= hour {
		i++
	}
	t := float32((hour - keys[i-1].hour) / (keys[i].hour - keys[i-1].hour))
	return keys[i-1].blend(keys[i], t*t*(3-2*t))
}

// light replaces the authored sun and sky with those of the chosen hour,
// then dims them behind rain clouds.
func (v *view) light(p *gfx.FramePacket, w *render.Atmosphere) {
	env := &p.Environment
	exposure := env.Exposure
	if exposure == 0 {
		exposure = 1
	}
	env.Intensity = 1
	if v.climate.set {
		d := daylight{sun: p.Sun.Direction, colour: p.Sun.Color, ambient: p.Sun.Ambient, fill: 1, disc: w.Daylight.SunRadius,
			zenith: w.Sky.Zenith, horizon: w.Sky.Horizon, fog: w.Fog.Color, shafts: 1, exposure: 1, haze: w.Daylight.Haze}.at(v.climate.hour, v.coastal)
		p.Sun.Direction, p.Sun.Color, p.Sun.Ambient = d.sun, d.colour, d.ambient
		w.Sky.Zenith, w.Sky.Horizon = d.zenith, d.horizon
		w.Sky.Ground = w.Sky.Ground.Mul(d.fill)
		w.Fog.Color, w.Fog.SunShafts = d.fog, w.Fog.SunShafts.Mul(d.shafts)
		w.Fog.GroundBounce = w.Fog.GroundBounce.Mul(d.fill * d.fill)
		w.Daylight.SunRadius, w.Daylight.Haze, w.Daylight.Night = d.disc, d.haze, d.night
		w.Daylight.StarAngle = float32(math.Mod(v.climate.hour, 24) * math.Pi / 12)
		env.Intensity = d.fill
		exposure *= d.exposure
		// The sky changes slowly. Spread the lighting captures over frames.
		env.SkyRefreshFrames = 6
	}
	if r := v.climate.rain; r > 0 {
		grey := func(c v3, dim float32) v3 {
			l := c.Dot(v3{.21, .72, .07})
			return c.Mul(1 - .8*r).Add(v3{.93 * l, l, 1.07 * l}.Mul(.8 * r)).Mul(1 - dim*r)
		}
		p.Sun.Color = p.Sun.Color.Mul(1 - .72*r)
		w.Sky.Zenith, w.Sky.Horizon = grey(w.Sky.Zenith, 0), grey(w.Sky.Horizon, .12)
		w.Fog.Color = grey(w.Fog.Color, .1)
		w.Fog.Density *= 1 + .6*r
		w.Fog.SunShafts = w.Fog.SunShafts.Mul(1 - .85*r)
		w.Clouds.Coverage = mix(w.Clouds.Coverage, .7, r)
		w.Daylight.Haze *= 1 + .8*r
		w.Daylight.SunRadius = max(.0001, w.Daylight.SunRadius*(1-r))
		env.Intensity *= 1 - .18*r
	}
	if v.climate.rain > 0 || v.climate.wet > 0 {
		env.Climate = gfx.Climate{Rain: v.climate.rain, Wetness: v.climate.wet, Seconds: env.Wind.Seconds}
	}
	env.Exposure = exposure
}

// rainfall fills a box around the camera. The packet moves with the bird,
// so its speed carries the drops past the camera like a headwind.
func (v *view) rainfall(p *gfx.FramePacket, f flight, eye v3) error {
	if v.climate.rain <= 0 {
		return nil
	}
	t := float32(math.Mod(f.clock, 100*tau))
	v.drops.Reset()
	v.drops.Environment.Climate = gfx.Climate{Rain: v.climate.rain, Seconds: t}
	v.drops.Environment.Wind.Velocity = [2]float32{-2.4, -1.1 + f.speed}
	field := render.RainField{Min: eye.Add(v3{-9, -7, -20}), Max: eye.Add(v3{9, 7, 2}), Count: 5200, Seed: 41}
	if err := field.Append(&v.drops, nil); err != nil {
		return err
	}
	dim := .3 + .7*p.Environment.Intensity
	for _, b := range v.drops.Billboards {
		// A drop right at the lens would cover the bird.
		if b.Position.Sub(eye).LenSqr() < 2.2 {
			continue
		}
		b.Color[0], b.Color[1], b.Color[2] = b.Color[0]*dim, b.Color[1]*dim, b.Color[2]*dim
		p.Billboards = append(p.Billboards, b)
	}
	return nil
}
