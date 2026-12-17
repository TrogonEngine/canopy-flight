package main

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
)

//go:embed forest.wgsl
var shader string

const program = "canopy.forest"

type view struct {
	trees       nursery
	noAO        bool
	r           *render.Renderer
	l           valley
	stream      stream
	material    gfx.MaterialID
	hero, other bird
	distant     [13]gfx.MeshID
	friends     []companion
	dome, mote  gfx.MeshID
	sea         *render.Ocean
	err         error
	noFog       bool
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
func config() render.Config {
	return render.Config{AntiAliasing: render.AAFXAA, ShadowSize: 64, ProbeSize: 16, RigidShaders: []string{program}}
}
func newView(r *render.Renderer, o options) (*view, error) {
	v := &view{noAO: o.noAO, noFog: o.noFog, r: r, l: landscape(o.seed), friends: birds(o.seed, o.birds)}
	if err := r.RegisterShader(r.MaterialProgram(program, shader, "ALPHA_MASK")); err != nil {
		return nil, err
	}
	m, err := r.CreateMaterial(&gfx.MaterialDesc{Shader: program, Label: "canopy", NoCastShadows: true, Params: gfx.MaterialParams{BaseColor: white.Vec4(1)}})
	if err != nil {
		return nil, err
	}
	v.material = m
	v.hero, v.other = v.bird(true), v.bird(false)
	for i := range v.distant {
		v.distant[i] = v.upload(distantBird(float32(i-6) / 6))
	}
	g := shape("sky shell", sky)
	g.ovoid(v3{}, white, mgl32.Ident4(), white, 24)
	for i := 0; i < len(g.Indices); i += 3 {
		g.Indices[i], g.Indices[i+1] = g.Indices[i+1], g.Indices[i]
	}
	v.dome = v.upload(g)
	g = shape("pollen", pollen)
	g.oval(v3{}, white, 0xffda70, 4)
	v.mote = v.upload(g)
	v.trees = v.grow(v.l)
	v.trees.groupDistant = !o.individualTrees
	if v.err != nil {
		return nil, v.err
	}
	terrain := &atlas{route: course(o.lat, o.lon, o.bearing), offline: o.offline, dir: o.cache}
	v.stream.start(terrain, v.l, v.trees, o.start)
	if err := v.stream.load(v, o.start, true); err != nil {
		v.stream.close()
		return nil, err
	}
	return v, nil
}
func (v *view) frame(p *gfx.FramePacket, f flight, w, h uint32, target gfx.ViewTarget) error {
	t, d := f.clock, f.distance
	x := v.l.path(d) + f.side
	ground := v.stream.ground(x, d)
	floor := max(0, ground)
	height := floor + f.alt + .14*sin(t*1.52)
	// Drop lower over open water and climb smoothly approaching land.
	height -= clamp(-ground/1.35, 0, 1) * min(5.7, max(0, f.alt-5)*.71)
	heading := float32(math.Atan(float64(v.l.path(d-1)-v.l.path(d+1))*.5)) - .23*f.bank
	rise := v.stream.ground(v.l.path(d+6), d+6) - v.stream.ground(v.l.path(d-6), d-6)
	slope := clamp(rise/12, -.34, .34) * (1 - .78*clamp((f.alt-14)/17, 0, 1))
	center := v3{x, height, 0}
	eye := center.Add(yaw(heading*.68 + f.camera + .13*sin(t*.79)).Mul4x1(v4{1.13, 1.02 - slope*1.5, 2.81, 0}).Vec3())
	focus := center.Add(v3{.27, .41 + .4*slope, -.45})
	view := mgl32.LookAtV(eye, focus, v3{-.09 * f.bank, 1, 0})
	p.Views = append(p.Views, gfx.View{Width: w, Height: h, Target: target, View: view, Proj: gfx.PerspectiveReverseZ(.97, float32(w)/float32(h), .053)})
	p.Environment = gfx.Environment{NoAO: v.noAO, AO: gfx.AmbientOcclusion{Radius: 1.18, Strength: 1.47, Bias: .034}, NoContactShadows: true, Bloom: .095}
	p.Sun = gfx.DirectionalLight{Color: white, Ambient: .2, Direction: v3{-.16, -.143, 1}}
	if !v.noFog {
		p.Environment.Fog = gfx.VolumetricFog{Density: mix(.005, .009, clamp(floor/30, 0, 1)), Color: v3{.083, .213, .235}, BaseHeight: floor + 10, Falloff: .052, Start: 5, Distance: 165, Sun: .044, Anisotropy: .58, NoiseScale: .032, Variation: .86, Steps: 14, Offset: v3{t * .56, 0, -float32(math.Mod(d, 32000))}}
	}
	p.Instances = append(p.Instances, v.instance(v.dome, at(eye).Mul4(uniform(4500)), white))
	if v.stream.hasSea || floor < 110 {
		if v.sea == nil {
			var err error
			v.sea, err = v.r.NewOcean(render.OceanConfig{Grid: 176, WindAngle: 3.17, Amplitude: 1.34})
			if err != nil {
				return err
			}
		}
		ocean := render.OceanFrame{Seconds: float64(t), Center: v3{x, 0, 0}, Origin: [2]float64{0, -d}, Bed: func(east, z float32) float32 {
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
	v.flock(p, f, height)
	bank := -.63*f.bank + .23*sin(t*1.24+.86)
	pose := at(center).Mul4(yaw(heading)).Mul4(pitch(.06 + slope*.55 + f.climb*.21)).Mul4(roll(bank))
	energy := .055 + .6*clamp(1.2*sin(t*2.17+.04)+.1+f.climb*.63, 0, 1)
	v.fly(p, v.hero, pose, t*11.5+.83, energy, -.51*cos(t*1.2)-.61, white)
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
