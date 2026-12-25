package main

import (
	_ "embed"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

//go:embed forest.wgsl
var shader string

//go:embed bird.wgsl
var birdShader string

const birdProgram = "canopy.plumage"
const program = "canopy.forest"

type view struct {
	cameraCut                bool
	flockCamera              bool
	swarm                    murmuration
	overhead, midday         bool
	trees                    nursery
	noAO, noShadows          bool
	agx                      bool
	climate                  climate
	drops                    gfx.FramePacket
	noWind, noClouds         bool
	cloudShadows             bool
	wood, plumage, flockMat  gfx.MaterialID
	r                        *render.Renderer
	l                        valley
	stream                   stream
	material                 gfx.MaterialID
	hero                     bird
	other                    [3]bird
	coastal                  bool
	distant                  [13]gfx.MeshID
	friends                  []companion
	mote                     gfx.MeshID
	sea                      *render.Ocean
	err                      error
	noFog, noHaze            bool
	noRays, fullAir, fast    bool
	noMotion, noDOF, noGrade bool
}

func (v *view) upload(g *geometry) gfx.MeshID {
	if v.err != nil {
		return 0
	}
	var m gfx.MeshID
	m, v.err = v.r.CreateMesh(&g.MeshData)
	return m
}
func (v *view) instance(id gfx.MeshID, t matrix, c v3) gfx.Instance {
	return gfx.Instance{Mesh: id, Material: v.material, Transform: t, Color: c.Vec4(1)}
}

const upscaleTemporal = "temporal"

func config() render.Config {
	return render.Config{SeparateShadowCasters: true, AntiAliasing: render.AAQuality, SampleCoverage: true, SampleAtmosphere: true, ShadowSize: 1536, ProbeSize: 16, RigidShaders: []string{program, birdProgram}}
}
func (o options) rendererConfig() render.Config {
	cfg := config()
	// This scene uses shadow maps and screen-space AO. On WebAssembly,
	// even a background BVH build would run on the frame thread.
	cfg.DisableRayTracing = runtime.GOOS == "js"
	cfg.GPUShadowCulling = o.swarm > 0
	cfg.ToneCurve = render.ToneCurve(o.tone)
	if o.tone == "" {
		cfg.ToneCurve = render.ToneAgX
	}
	if o.upscale != upscaleTemporal {
		cfg.Upscaler = render.Upscaler(o.upscale)
	}
	if o.lowLatency {
		cfg.FramesInFlight = 1
	}
	cfg.AntiAliasing = render.AATemporal4x
	if o.fast {
		cfg.AntiAliasing = render.AAFXAA
		cfg.ResolutionScale = .75
		cfg.ShadowSize = 768
		cfg.Cascades = 2
	}
	if o.upscale == upscaleTemporal {
		// Temporal AA rebuilds the output size from jittered smaller frames.
		cfg.ResolutionScale = .75
	}
	if o.supersample {
		cfg.ResolutionScale = 2
		cfg.AntiAliasing = render.AAOff
	}
	if o.aa != "" {
		cfg.AntiAliasing = render.AntiAliasing(o.aa)
	}
	cfg.SampleCoverage = !o.noCoverage
	cfg.SampleAtmosphere = !o.noSampleAir
	cfg.TemporalAtmosphere = !o.noAirFilter && !o.fullAir && !o.fast && !o.supersample
	return cfg
}

// windowConfig lowers the resolution in steps when the GPU misses 60 frames
// per second. Temporal AA rebuilds the full size, so other modes stay fixed.
func (o options) windowConfig() render.Config {
	cfg := o.rendererConfig()
	temporal := cfg.AntiAliasing == render.AATemporal || cfg.AntiAliasing == render.AATemporal4x
	if temporal && !o.noAdaptive && cfg.Upscaler == "" && runtime.GOOS != "js" {
		cfg.AdaptiveFrameBudget = time.Second / 60
	}
	return cfg
}

func newView(r *render.Renderer, o options) (*view, error) {
	v := &view{
		flockCamera: o.flockCamera,
		overhead:    o.overhead, midday: o.midday,
		noMotion: o.noMotion, noDOF: o.noDOF, noGrade: o.noGrade,
		noWind: o.noWind, noClouds: o.noClouds, noShadows: o.noShadows, cloudShadows: o.cloudShadows,
		agx: r.ToneCurve() == render.ToneAgX, climate: newClimate(o), noAO: o.noAO, noFog: o.noFog, noHaze: o.noHaze, noRays: o.noRays, fullAir: o.fullAir, fast: o.fast,
		r: r, l: landscape(o.seed), friends: birds(o.seed, o.birds),
	}
	if err := r.RegisterShader(r.MaterialProgram(program, shader, "ALPHA_MASK", "LEAF_RELIEF")); err != nil {
		return nil, err
	}
	m, err := r.CreateMaterial(&gfx.MaterialDesc{Shader: program, Label: "canopy", NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: white.Vec4(1)}})
	if err != nil {
		return nil, err
	}
	v.material = m
	v.wood, err = r.CreateMaterial(&gfx.MaterialDesc{Shader: program, Label: "tree bark", Wind: gfx.WindBend{Bend: .54}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1)}})
	if err != nil {
		return nil, err
	}
	if err := v.setupBirds(); err != nil {
		return nil, err
	}
	if err := v.setupSwarm(o.seed, o.swarm); err != nil {
		return nil, err
	}
	g := shape("pollen", pollen)
	g.oval(v3{}, white, 0xffda70, 4)
	v.mote = v.upload(g)
	v.trees = v.grow(v.l, !o.individualTrees, !o.noImportedTrees)
	if v.err != nil {
		return nil, v.err
	}
	terrain := &atlas{measured: o.measured, route: course(o.lat, o.lon, o.bearing), offline: o.offline, dir: o.cache}
	v.stream.start(terrain, v.l, v.trees, o.start)
	if err := v.stream.load(v, o.start, true); err != nil {
		v.stream.close()
		return nil, err
	}
	// Do not present bare branches while masked leaves compile.
	if err := r.PrewarmMaterials(); err != nil {
		v.stream.close()
		return nil, err
	}
	v.coastal = v.stream.hasSea
	return v, nil
}

func (v *view) setupBirds() error {
	r := v.r
	var err error
	if err := r.RegisterShader(r.MaterialProgram(birdProgram, birdShader)); err != nil {
		return err
	}
	plumage := gfx.MaterialDesc{Shader: birdProgram, Label: "plumage", Params: gfx.MaterialParams{BaseColor: white.Vec4(1)}}
	v.plumage, err = r.CreateMaterial(&plumage)
	if err != nil {
		return err
	}
	plumage.NoCastShadows = true
	v.flockMat, err = r.CreateMaterial(&plumage)
	if err != nil {
		return err
	}
	v.hero = v.bird(true, 0)
	for i := range v.other {
		v.other[i] = v.bird(false, i)
	}
	for i := range v.distant {
		v.distant[i] = v.upload(distantBird(float32(i-6) / 6))
	}
	return v.err
}

var sunDirection = v3{-.49, -.36, 1}

func (v *view) frame(p *gfx.FramePacket, f flight, w, h uint32, target gfx.ViewTarget) error {
	// Camera and formation rates are integer hundredths of a radian per second.
	t, d := float32(math.Mod(f.clock, 100*tau)), f.distance
	x := v.l.path(d) + f.side
	ground := v.stream.ground(x, d)
	floor := max(0, ground)
	height := floor + f.alt + .14*sin(t*1.52)
	// Keep the automatic climb and the manual hand-off continuous,
	// preserving the minimum and maximum controlled altitudes.
	height += 11 * ramp(21, 35, f.alt) * (1 - ramp(35, 62, f.alt)) * ramp(250, 650, floor)
	// Drop lower over open water and climb smoothly approaching land.
	height -= clamp(-ground/1.35, 0, 1) * min(5.7, max(0, f.alt-5)*.71)
	heading := float32(math.Atan(float64(v.l.path(d-1)-v.l.path(d+1))*.5)) - .23*f.bank
	rise := v.stream.ground(v.l.path(d+6), d+6) - v.stream.ground(v.l.path(d-6), d-6)
	slope := clamp(rise/12, -.34, .34) * (1 - .78*clamp((f.alt-14)/17, 0, 1))
	center := v3{x, height, 0}
	eye := center.Add(yaw(heading*.68 + f.camera + .13*sin(t*.79)).Mul4x1(v4{1.26, 1.07 - slope*1.5, 2.94, 0}).Vec3())
	// Lift the view toward the skyline once the bird clears the mountain canopy.
	skyline := .338 * ramp(21, 34, f.alt) * ramp(250, 650, floor)
	// In profile the nearer wing sweeps toward the camera on the downstroke.
	sideView := ramp(.1, 1.04, abs(f.camera))
	focus := center.Add(v3{.27, .41 + .4*slope + skyline - sideView*(skyline+.21), -.45})
	if v.coastal {
		eye[1] += .64 * (1 - sideView)
		focus[1] -= .36 * (1 - sideView)
	}
	// Follow the head in profile, leaving room for the near wing to fold.
	eye = center.Add(eye.Sub(center).Mul(1 - .17*sideView))
	eye[1] -= .32 * sideView
	focus = focus.Add(v3{-.19, -.16, .29}.Mul(sideView))
	if f.swarming {
		eye = center.Add(yaw(f.camera).Mul4x1(v4{.36, .34, 3.58, 0}).Vec3())
		focus = center.Add(v3{0, .86, -.35})
	}
	if v.overhead {
		eye = center.Add(v3{.36, 4.8, 2.71})
		focus = center.Add(v3{0, 0, -.46})
	}
	fov := float32(.97)
	watch := v.flockCamera && !v.overhead
	if watch {
		// Track the overall turn with a slow pan, keeping the peaks in shot.
		eye = center.Add(v3{6 * sin(.21*t), -3, 10})
		focus = center.Add(v3{6 * sin(.57*t+.84), 34 + 1.6*sin(.89*t), -111})
		fov = .95 + .022*cos(.46*t)
	}
	view := mgl32.LookAtV(eye, focus, v3{-.09 * f.bank, 1, 0})
	distance := -view.Mul4x1(center.Vec4(1))[2]
	if watch {
		distance = focus.Sub(eye).Len()
	}
	p.Views = append(p.Views, gfx.View{Width: w, Height: h, Target: target, Lens: v.flightLens(f, h, distance), View: view, Proj: gfx.PerspectiveReverseZ(fov, float32(w)/float32(h), .053)})
	p.Environment = gfx.Environment{NoAO: v.noAO, AO: gfx.AmbientOcclusion{Radius: 1.42, Strength: 1.6, Bias: .029}, Bloom: .068}
	if v.agx {
		p.Environment.Exposure = 1.5
	}
	p.Sun = gfx.DirectionalLight{Color: white, Ambient: .2, Direction: sunDirection, Shadows: !v.noShadows, ShadowDistance: 96}
	if v.coastal {
		p.Sun.Direction = v3{.22, -.81, -1}
	}
	if v.midday {
		p.Sun.Direction = v3{.17, -1, -.38}
	}
	breeze := mgl32.Vec2{-5.9, -2.8}
	if v.noWind {
		breeze = mgl32.Vec2{}
	} else {
		// The central gap funnels air down the valley. Segment endpoints
		// follow the path at fixed distances ahead of the chase camera.
		wind := gfx.Wind{Velocity: breeze, Seconds: t, Gust: .93, Offset: mgl32.Vec2{0, -float32(math.Mod(d, 1024))}}
		for j := range wind.Tunnels {
			z := float64(j*32 - 16)
			wind.Tunnels[j] = gfx.WindTunnel{Start: mgl32.Vec2{v.l.path(d + z), -float32(z)}, End: mgl32.Vec2{v.l.path(d + z + 32), -float32(z + 32)}, Radius: 26, Speed: 6.4}
		}
		p.Environment.Wind = wind
	}
	weather := render.HumidAtmosphere(1033)
	p.Environment.HalfResolutionAtmosphere = !v.fullAir
	if v.coastal {
		weather = render.CoastalAtmosphere(0, 1033)
	} else {
		weather.Fog.Variation = .62
		weather.Fog.Start = 4.6
		weather.Fog.GroundBounce = v3{.075, .17, .095}
		if !v.noRays && !v.noShadows {
			weather.Fog.SunShafts = v3{4.9, 2.98, 1.28}
			weather.Fog.Steps = 24
		}
	}
	if v.flockCamera && !v.midday {
		p.Sun.Direction = v3{-.47, -.176, 1}
		p.Sun.Color = v3{1.04, .58, .32}
		p.Sun.Ambient = .11
		weather.Sky.Zenith = v3{.056, .092, .205}
		weather.Sky.Horizon = v3{.98, .395, .19}
		weather.Fog.Color = v3{.26, .16, .18}
		weather.Fog.SunShafts = weather.Fog.SunShafts.Mul(.38)
		weather.Clouds.Coverage = .24
		weather.Daylight.Haze = .00048
		weather.Daylight.SunRadius = .025
	}
	if v.noRays || v.noShadows {
		weather.Fog.SunShafts = v3{}
	}
	if v.fast {
		p.Sun.ShadowDistance = 62
		weather.Fog.Steps = 13
		weather.Clouds.Steps = 10
	}
	if v.cloudShadows && !v.noShadows {
		weather.Clouds.ShadowStrength = .85
	}
	v.light(p, &weather)
	weather.Apply(&p.Environment, render.AtmosphereFrame{
		GroundHeight: floor, Origin: [2]float64{0, -d}, Seconds: f.clock,
		NoClouds: v.noClouds, NoFog: v.noFog, NoHaze: v.noHaze,
	})
	if v.stream.hasSea || floor < 110 {
		if v.sea == nil {
			var err error
			v.sea, err = v.r.NewOcean(render.OceanConfig{Grid: 224, WindAngle: 3.46, Amplitude: 1.48})
			if err != nil {
				return err
			}
		}
		ocean := render.OceanFrame{Seconds: f.clock, Center: v3{x, 0, 0}, Origin: [2]float64{0, -d}, Bed: func(east, z float32) float32 {
			depth := v.stream.ground(east, d-float64(z))
			edge := clamp((max(abs(east), abs(z)-100)-65)/21, 0, 1)
			if edge == 0 {
				return depth
			}
			distant := float32(-20)
			if v.stream.shelf != nil {
				distant = v.stream.shelf.bed(east, float32(d-float64(v.stream.horizonBase*strip))-z)
			}
			return mix(depth, distant, edge)
		}}
		if err := v.sea.Append(p, ocean); err != nil {
			return err
		}
	}
	if err := v.landscape(p, d); err != nil {
		return err
	}
	if err := v.rainfall(p, f, eye); err != nil {
		return err
	}
	if !watch {
		v.flock(p, f, height)
	}
	v.swarm.appendTo(p, f.clock, center)
	if watch {
		return v.err
	}
	bank := -.63*f.bank + .23*sin(t*1.24+.86)
	pose := at(center).Mul4(yaw(heading)).Mul4(pitch(.06 + slope*.55 + f.climb*.21)).Mul4(roll(bank))
	energy := .055 + .6*clamp(1.2*sin(t*2.17+.04)+.1+f.climb*.63, 0, 1)
	// Brief glances leave the head steady between turns.
	look := -.10 - .19*cos(t*.72) - .42*ramp(.38, .96, sin(t*1.37-.73)) + .26*f.bank
	v.fly(p, 0, v.hero, pose, t*11.5+.83, energy, look, white)
	for i := range 115 {
		a := float32(i)
		z := float32(math.Mod(d+float64(i)*1.314, 29)) - 27
		loc := v3{x + 10*cos(a*47) + .4*sin(t+a), height + 5*sin(a*5.3) + .2*sin(2*t+a), z}
		p.Instances = append(p.Instances, v.instance(v.mote, at(loc).Mul4(uniform(.009+.006*cos(a))), white))
	}
	if v.err != nil {
		return fmt.Errorf("forest: %w", v.err)
	}
	return nil
}

// The chase camera tracks the trogon. Keep its wings inside the sharp
// region and scale the lens footprint with the output resolution.
func (v *view) flightLens(f flight, height uint32, focus float32) gfx.Lens {
	l := gfx.Lens{Cut: v.cameraCut}
	v.cameraCut = false
	l.Origin[2] = -f.distance
	if v.fast && (!v.noMotion || !v.noDOF) {
		l.SamplePairs = 2
	}
	if !v.noMotion && !f.paused {
		l.MotionBlur = .29
		l.MotionStart = focus + 1.35
		l.MaxMotionPixels = float32(height) * .009
	}
	if !v.noDOF {
		l.FocusDistance = focus
		l.DefocusPixels = float32(height) * .00095
	}
	if !v.noGrade {
		l.Vignette, l.Contrast, l.Vibrance = .18, .12, .08
		if v.agx {
			// AgX is flatter than ACES. Restore the depth of the forest
			// while keeping its gentle roll-off in the sunlit mist.
			l.Contrast, l.Vibrance = .9, .36
		}
	}
	return l
}
