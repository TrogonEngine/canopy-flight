package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/trogonengine/trogon/core"
	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/core/contracts/platform"
	"github.com/trogonengine/trogon/render"
	"github.com/trogonengine/trogon/render/wgpu"
	"github.com/trogonengine/trogon/render/window"
)

type options struct {
	flockCamera                          bool
	swarm                                int
	interpolate, lowLatency              bool
	aa, upscale, tone                    string
	hour                                 float64
	hourSet                              bool
	dayLength                            time.Duration
	rain                                 float32
	noAdaptive                           bool
	noAirFilter                          bool
	supersample, noCoverage, noSampleAir bool
	overhead, midday, profile            bool
	measured                             bool
	coast                                bool
	noWind, noClouds                     bool
	cloudShadows                         bool
	noAO, noShadows                      bool
	noFog, noHaze                        bool
	noRays, fullAir, fast                bool
	noMotion, noDOF, noGrade             bool
	seed                                 uint64
	birds, w, h, frames, fps             int
	lat, lon, bearing, start, seconds    float64
	offline, resume, autosave            bool
	individualTrees, noImportedTrees     bool
	cache                                string
	saved                                *checkpoint
	png, dir, video                      string
	duration                             time.Duration
}

func main() {
	runtime.LockOSThread()
	var o options
	flag.Uint64Var(&o.seed, "seed", 17, "forest and flock seed")
	flag.Float64Var(&o.lat, "lat", startLat, "initial latitude in degrees")
	flag.Float64Var(&o.lon, "lon", startLon, "initial longitude in degrees")
	flag.Float64Var(&o.bearing, "heading", 8, "starting direction clockwise from north")
	flag.Float64Var(&o.start, "distance", 0, "start along the route in metres")
	flag.Float64Var(&o.seconds, "time", 0, "advance animation in seconds at startup")
	flag.BoolVar(&o.measured, "measured-terrain", false, "disable added ridge relief outside the flight corridor")
	flag.BoolVar(&o.coast, "coast", false, "fly along the Brazilian coast")
	flag.BoolVar(&o.noWind, "no-wind", false, "disable vegetation wind and cloud drift")
	flag.BoolVar(&o.noClouds, "no-clouds", false, "disable volumetric mountain clouds")
	flag.BoolVar(&o.cloudShadows, "cloud-shadows", false, "cast moving cloud shadows on the landscape and mist")
	flag.BoolVar(&o.noShadows, "no-shadows", false, "disable sunlight and contact shadows")
	flag.BoolVar(&o.noAO, "no-ao", false, "disable ambient occlusion")
	flag.BoolVar(&o.noMotion, "no-motion-blur", false, "disable camera motion blur")
	flag.BoolVar(&o.noDOF, "no-dof", false, "disable depth of field")
	flag.BoolVar(&o.noGrade, "no-grade", false, "disable vignette and colour adjustments")
	flag.BoolVar(&o.overhead, "overhead", false, "start with the high chase camera")
	flag.BoolVar(&o.midday, "midday", false, "use a higher sun angle")
	flag.BoolVar(&o.profile, "profile", false, "start with the side camera")
	flag.BoolVar(&o.noRays, "no-rays", false, "disable enhanced volumetric sun shafts")
	flag.BoolVar(&o.fullAir, "full-atmosphere", false, "trace the atmosphere at full output resolution")
	flag.BoolVar(&o.supersample, "supersample", false, "shade a 2x2 grid per pixel for high quality captures (expensive)")
	flag.BoolVar(&o.lowLatency, "low-latency", false, "limit the renderer to one outstanding GPU frame")
	flag.BoolVar(&o.interpolate, "interpolate", false, "insert GPU midpoint images in temporal AA sequences (2N-1 PNGs)")
	flag.StringVar(&o.upscale, "upscale", "", "scene reconstruction at 75% resolution (temporal, fsr1 or bilinear)")
	flag.StringVar(&o.tone, "tone", string(render.ToneAgX), "tone curve (agx or aces)")
	flag.StringVar(&o.aa, "aa", "", "scene anti-aliasing (taa4x, taa, quality, spatial, msaa4x, fxaa, auto, off). Defaults to taa4x, fxaa with -fast, off with -supersample")
	flag.Func("hour", "local hour from 0 to 24 (default the light of the starting place)", func(s string) (err error) {
		o.hour, err = strconv.ParseFloat(s, 64)
		o.hourSet = true
		return err
	})
	flag.DurationVar(&o.dayLength, "day-length", 0, "run a full day in this time, such as 4m (0 stops the clock)")
	rain := flag.Float64("rain", 0, "rain from 0 to 1")
	flag.BoolVar(&o.noAdaptive, "no-adaptive", false, "keep the resolution fixed when the GPU falls behind")
	flag.BoolVar(&o.noAirFilter, "no-air-filter", false, "disable depth-aware spatial and temporal filtering of reduced atmosphere")
	flag.BoolVar(&o.noSampleAir, "no-sample-air", false, "use one atmosphere depth per pixel at MSAA edges")
	flag.BoolVar(&o.noCoverage, "no-coverage", false, "use whole-pixel leaf cutouts and detail fades with MSAA")
	flag.BoolVar(&o.fast, "fast", false, "render the scene at 75% resolution with smaller shadow and atmosphere budgets")
	flag.BoolVar(&o.noHaze, "no-haze", false, "disable distance haze while keeping local mist")
	flag.BoolVar(&o.noFog, "no-fog", false, "disable volumetric mist")
	flag.BoolVar(&o.noImportedTrees, "no-imported-trees", false, "skip the four Poly Haven trees and their textures")
	flag.BoolVar(&o.individualTrees, "individual-trees", false, "keep separate trees in the most distant forest sections")
	flag.BoolVar(&o.offline, "offline", false, "only use bundled and cached elevation")
	flag.StringVar(&o.cache, "cache", cacheDir(), "terrain cache directory, empty to disable")
	flag.BoolVar(&o.resume, "resume", false, "continue the flight saved with K")
	flag.BoolVar(&o.autosave, "autosave", false, "save the last position on normal exit")
	flag.BoolVar(&o.flockCamera, "flock-camera", false, "watch the murmuration from a wide sunset camera")
	flag.IntVar(&o.swarm, "murmuration", 0, "additional GPU-animated birds in the sky (0 to 1000000)")
	flag.IntVar(&o.birds, "birds", 135, "number of other birds")
	flag.IntVar(&o.w, "width", 1280, "width")
	flag.IntVar(&o.h, "height", 720, "height")
	flag.StringVar(&o.video, "video", "", "save an MP4 using FFmpeg")
	flag.StringVar(&o.png, "png", "", "save a single frame")
	flag.StringVar(&o.dir, "output", "", "directory for a PNG sequence")
	flag.IntVar(&o.frames, "frames", 120, "frames in sequence")
	flag.IntVar(&o.fps, "fps", 30, "sequence frame rate")
	flag.DurationVar(&o.duration, "duration", 0, "automatic window close delay")
	flag.Parse()
	o.rain = float32(*rain)
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(o options) error {
	if o.video != "" {
		if o.png != "" || o.dir != "" {
			return fmt.Errorf("choose one of -video, -png or -output")
		}
		if o.w%2 != 0 || o.h%2 != 0 {
			return fmt.Errorf("-video needs an even width and height")
		}
	}
	if o.fast && o.supersample {
		return fmt.Errorf("choose either -fast or -supersample")
	}
	if o.upscale == upscaleTemporal {
		mode := o.rendererConfig().AntiAliasing
		if o.supersample || mode != render.AATemporal && mode != render.AATemporal4x {
			return fmt.Errorf("-upscale temporal requires -aa taa or taa4x without -supersample")
		}
	}
	if o.interpolate {
		mode := o.rendererConfig().AntiAliasing
		if o.dir == "" || (mode != render.AATemporal && mode != render.AATemporal4x) {
			return fmt.Errorf("-interpolate requires -output and -aa taa or taa4x")
		}
	}
	if o.coast {
		o.lat, o.lon, o.bearing = coastLat, coastLon, coastHeading
	}
	if o.resume {
		if err := o.restore(); err != nil {
			return err
		}
	}
	if o.flockCamera && o.swarm == 0 {
		return fmt.Errorf("-flock-camera requires -murmuration with a positive bird count")
	}
	if o.swarm < 0 || o.swarm > maxMurmuration {
		return fmt.Errorf("-murmuration must be between 0 and %d", maxMurmuration)
	}
	if !(math.Abs(o.lat) <= 85 && math.Abs(o.lon) <= 180 && math.Abs(o.bearing) < 1e6 && math.Abs(o.start) < 1e10 && o.seconds >= 0 && o.seconds < 1e7) || o.birds < 0 || o.birds > 10000 || o.w <= 0 || o.h <= 0 || o.w > 8192 || o.h > 8192 || o.frames <= 0 || o.fps <= 0 || o.fps > 240 {
		return fmt.Errorf("invalid route, population or output size")
	}
	if !(o.hour >= 0 && o.hour <= 24) || !(o.rain >= 0 && o.rain <= 1) || o.dayLength < 0 || o.dayLength > 0 && o.dayLength < 10*time.Second {
		return fmt.Errorf("-hour must be from 0 to 24, -rain from 0 to 1 and -day-length at least 10s")
	}
	o.start += o.seconds * 9
	if o.png != "" || o.dir != "" || o.video != "" {
		return capture(o)
	}
	win := window.New(window.Config{Title: "Canopy Flight   /   Trogon Engine", Width: o.w, Height: o.h, MaxFPS: 60, PreferCanvasFormat: true})
	rp := render.NewPlugin(o.windowConfig())
	g := &game{o: o, f: initial(o)}
	app := core.NewApp(win, wgpu.NewPlugin(wgpu.Config{}), rp, g)
	if o.duration > 0 {
		timer := time.AfterFunc(o.duration, app.RequestQuit)
		defer timer.Stop()
	}
	if err := win.Drive(context.Background(), app); err != nil {
		return err
	}
	if g.err != nil {
		return g.err
	}
	if err := rp.Err(); err != nil {
		return err
	}
	if o.autosave {
		return saveFlight(o, g.f)
	}
	return nil
}

type flight struct {
	distance                                     float64
	clock                                        float64
	alt, side, bank, climb, speed, camera, angle float32
	swarming, paused, manual                     bool
}

func initial(o options) flight {
	if c := o.saved; c != nil {
		return flight{swarming: o.swarm > 0, distance: c.Distance, clock: c.Clock, alt: c.Alt, side: c.Side, camera: c.Camera, speed: c.Speed, bank: c.Bank, climb: c.Climb, angle: c.Angle, manual: c.Manual}
	}
	var angle float32
	if o.profile {
		angle = 1.04
	}
	return flight{swarming: o.swarm > 0, camera: angle, angle: angle, distance: o.start, clock: o.seconds, alt: cruise(o.seconds, o.swarm > 0), speed: 9}
}

// A slow climb opens a view of the ridges before descending under the canopy.
func cruise(seconds float64, swarming bool) float32 {
	if swarming {
		return 46
	}

	t := float32(math.Mod(seconds, 23))
	u := clamp((sin(t*tau/23-1.45)+.34)/1.27, 0, 1)
	return 13.5 + 22*u*u*(3-2*u)
}
func (f *flight) advance(dt, turn, vertical float32, boost bool, limit float64) {
	if f.paused {
		return
	}
	target := float32(9)
	if boost {
		target = 18
	}
	f.speed = mix(f.speed, target, min(dt*3, 1))
	f.clock += float64(dt)
	f.distance = min(limit, f.distance+float64(dt*f.speed))
	f.bank = mix(f.bank, turn, min(dt*4, 1))
	f.climb = mix(f.climb, vertical, min(dt*4, 1))
	f.side = clamp(f.side+dt*f.bank*5, -3.1, 3.1)
	if vertical != 0 {
		f.manual = true
	}
	if f.manual {
		f.alt = clamp(f.alt+dt*f.climb*6, 5, 62)
	} else {
		targetAlt := cruise(f.clock, f.swarming)
		f.alt = mix(f.alt, targetAlt, min(dt*3, 1))
	}
	f.camera = mix(f.camera, f.angle, min(dt*4, 1))
}

type controls struct {
	turn, climb float32
	boost       bool
}

// Sample the fractional tick with the same controls and terrain bound as
// the fixed simulation. Only the presentation copy advances between ticks.
func (f flight) sample(dt float32, c controls, limit float64) flight {
	if dt > 0 {
		f.advance(dt, c.turn, c.climb, c.boost, limit)
	}
	return f
}

type game struct {
	input controls
	core.BasePlugin
	o   options
	f   flight
	v   *view
	err error
}

func (*game) ID() string { return "canopy.flight" }
func (*game) Requires() []core.Capability {
	return []core.Capability{gfx.CapRenderer, platform.CapWindow}
}
func (g *game) Init(app *core.App) error {
	r := app.MustResource[gfx.Renderer]().(*render.Renderer)
	if d, ok := app.MustResource[gfx.Device]().(gfx.SurfaceDevice); ok {
		if err := r.PrewarmBuiltins(d.SurfaceFormat()); err != nil {
			return err
		}
	}
	if g.o.windowConfig().AdaptiveFrameBudget > 0 {
		// A change of resolution must not wait for a shader.
		r.PrewarmSettings()
	}
	g.v, g.err = newView(r, g.o)
	if g.err == nil {
		g.err = g.prepareBrowser(r)
		if g.err != nil {
			g.v.stream.close()
			g.v = nil
		}
	}
	return g.err
}
func (g *game) Shutdown(*core.App) error {
	if g.v != nil {
		g.v.stream.close()
	}
	return nil
}
func (g *game) Build(app *core.App) error {
	if err := app.AddSystem(core.FixedUpdate, core.System{Name: "canopy.flight", ReadsRes: core.Types(core.T[*core.InputSnapshot]()), Run: func(ctx *core.SystemCtx) {
		in := ctx.MustResource[*core.InputSnapshot]()
		press := func(k platform.Key) bool { return in.Focused() && in.Pressed(core.DeviceKeyboard, uint16(k)) }
		held := func(k platform.Key) bool { return in.Focused() && in.Down(core.DeviceKeyboard, uint16(k)) }
		if press(platform.KeyEscape) {
			app.RequestQuit()
		}
		if press(platform.KeyK) {
			if err := saveFlight(g.o, g.f); err != nil {
				fmt.Fprintln(os.Stderr, "Couldn't save flight.", err)
			} else {
				fmt.Println("Flight saved. Use -resume to continue.")
			}
		}
		if press(platform.KeyB) {
			g.v.cameraCut = true
			g.v.overhead = !g.v.overhead
		}
		if press(platform.KeyH) {
			g.v.midday = !g.v.midday
		}
		if press(platform.KeyN) {
			g.v.climate.nextHour()
		}
		if press(platform.KeyT) {
			g.v.climate.nextRain()
		}
		if press(platform.KeyV) {
			g.v.noFog = !g.v.noFog
		}
		if press(platform.KeyJ) {
			g.v.noHaze = !g.v.noHaze
		}
		if press(platform.KeyG) {
			g.v.noRays = !g.v.noRays
		}
		if press(platform.KeyM) {
			g.v.noMotion = !g.v.noMotion
		}
		if press(platform.KeyF) {
			g.v.noDOF = !g.v.noDOF
		}
		if press(platform.KeyL) {
			g.v.noGrade = !g.v.noGrade
		}
		if press(platform.KeyP) {
			g.f.paused = !g.f.paused
		}
		if press(platform.KeyC) {
			g.v.cameraCut = g.v.cameraCut || g.v.overhead
			g.v.overhead = false
			switch g.f.angle {
			case 0:
				g.f.angle = 1.04
			case 1.04:
				g.f.angle = -1.04
			default:
				g.f.angle = 0
			}
		}
		if press(platform.KeyR) {
			g.v.cameraCut = true
			g.v.overhead = false
			g.f.side = 0
			g.f.manual = false
			g.f.angle = 0
		}
		var turn, climb float32
		if held(platform.KeyA) || held(platform.KeyLeft) {
			turn--
		}
		if held(platform.KeyD) || held(platform.KeyRight) {
			turn++
		}
		if held(platform.KeyW) || held(platform.KeyUp) {
			climb++
		}
		if held(platform.KeyS) || held(platform.KeyDown) {
			climb--
		}
		g.input = controls{turn, climb, held(platform.KeySpace) || held(platform.KeyLeftShift)}
		dt := 1 / float32(max(1, ctx.Time().TickRate))
		g.f = g.f.sample(dt, g.input, g.v.stream.limit())
		if !g.f.paused {
			g.v.climate.advance(dt)
		}
	}}); err != nil {
		return err
	}
	return app.AddSystem(core.PostUpdate, core.System{Name: "canopy.frame", Before: []string{render.SystemPublish}, ReadsRes: core.Types(core.T[platform.Window]()), WritesRes: core.Types(core.T[*gfx.Packets](), core.T[gfx.Renderer]()), Run: func(ctx *core.SystemCtx) {
		pk := ctx.MustResource[*gfx.Packets]()
		pk.Invalidate()
		if !pk.Extract(ctx.Time()) {
			return
		}
		w, h := ctx.MustResource[platform.Window]().FramebufferSize()
		if w <= 0 || h <= 0 {
			return
		}
		pose := g.f
		if runtime.GOOS == "js" {
			tm := ctx.Time()
			pose = pose.sample(tm.Alpha/float32(max(1, tm.TickRate)), g.input, g.v.stream.limit())
		}
		if g.err = g.v.stream.load(g.v, pose.distance, false); g.err == nil {
			g.err = g.v.frame(pk.Back(), pose, uint32(w), uint32(h), gfx.TargetSurface)
		}
		if g.err != nil {
			app.RequestQuit()
		}
	}})
}
func capture(o options) (result error) {
	dev, err := wgpu.Open(wgpu.Config{Backend: gfx.Backend(os.Getenv("GOD3_GFX_BACKEND"))})
	if err != nil {
		return err
	}
	defer dev.Close()
	r, err := render.New(dev, o.rendererConfig())
	if err != nil {
		return err
	}
	defer r.Close()
	v, err := newView(r, o)
	if err != nil {
		return err
	}
	defer v.stream.close()
	if err := r.PrewarmBuiltins(); err != nil {
		return err
	}
	var p gfx.FramePacket
	f := initial(o)
	img := image.NewNRGBA(image.Rect(0, 0, o.w, o.h))
	count := 1
	var video *videoWriter
	if o.video != "" {
		video, err = startVideo(o)
		if err != nil {
			return err
		}
		defer func() {
			if err := video.close(); result == nil {
				result = err
			}
		}()
		count = o.frames
	}
	if o.dir != "" {
		if err := os.MkdirAll(o.dir, 0755); err != nil {
			return err
		}
		count = o.frames
	}
	var mid *image.NRGBA
	if o.interpolate {
		mid = image.NewNRGBA(img.Bounds())
	}
	for i := range count {
		p.Reset()
		p.Frame = uint64(i + 1)
		if err := v.stream.load(v, f.distance, true); err != nil {
			return err
		}
		if err := v.frame(&p, f, uint32(o.w), uint32(o.h), gfx.TargetOffscreen); err != nil {
			return err
		}
		for tries := 0; ; tries++ {
			if err := r.Render(&p); err != nil {
				return err
			}
			if err := r.ReadView(0, img.Pix); err != nil {
				return err
			}
			if !r.Settled(0).Incomplete && r.Pipelines().Settled() {
				break
			}
			if tries > 30 {
				return fmt.Errorf("renderer did not settle")
			}
		}
		if r.Stats().Shaders.ErrorDraws != 0 {
			return fmt.Errorf("forest shader unavailable")
		}
		path := o.png
		if o.dir != "" {
			index := i
			if o.interpolate {
				index = 2 * i
				if i > 0 {
					id, ok, err := r.InterpolateView(0)
					if err != nil {
						return err
					}
					if ok {
						if err := gfx.ReadPixelsRegion(dev, id, gfx.FormatRGBA8Unorm, uint32(o.w), uint32(o.h), mid.Pix); err != nil {
							return err
						}
					} else {
						// Hold a real frame across cuts or a pipeline warm-up.
						copy(mid.Pix, img.Pix)
					}
					if err := savePNG(filepath.Join(o.dir, fmt.Sprintf("%05d.png", index-1)), mid); err != nil {
						return err
					}
				}
			}
			path = filepath.Join(o.dir, fmt.Sprintf("%05d.png", index))
		}
		if video != nil {
			path = o.video
			if _, err := video.input.Write(img.Pix); err != nil {
				return fmt.Errorf("writing video frame %d: %w", i, err)
			}
		} else if err := savePNG(path, img); err != nil {
			return err
		}
		if i == 0 || i == count-1 {
			lat, lon := course(o.lat, o.lon, o.bearing).location(f.distance, float64(v.l.path(f.distance)+f.side))
			population := o.birds + o.swarm + 1
			if v.flockCamera && !v.overhead {
				population = o.swarm
			}
			fmt.Printf("%.6f, %.6f | %.1f m terrain | %d instances | %d birds | %s\n", lat, lon, v.stream.ground(v.l.path(f.distance)+f.side, f.distance), len(p.Instances), population, path)
		}
		if i+1 < count {
			f.advance(1/float32(o.fps), 0, 0, false, v.stream.limit())
			v.climate.advance(1 / float32(o.fps))
		}
	}
	if o.autosave {
		return saveFlight(o, f)
	}
	return nil
}

func savePNG(path string, img image.Image) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	err = png.Encode(file, img)
	ce := file.Close()
	if err != nil {
		return err
	}
	return ce
}
