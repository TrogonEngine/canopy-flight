package main

import (
	"math"

	"github.com/trogonengine/trogon/core/contracts/gfx"
)

const (
	birdsPerChunk  = 128
	maxMurmuration = 1_000_000
)

type swarmChunk struct {
	mesh                                      gfx.MeshID
	u, across, rise, depth, phase, rate, fork float32
}

type murmuration struct {
	chunks   []swarmChunk
	material gfx.MaterialID
}

// Each mesh holds a cloud of birds, reused across the flight. Two sparse
// targets put a phase-shifted wing stroke on each tip. One slower target
// lets the birds drift apart without uploading per-bird transforms.
func swarmMesh(r random, count int) *geometry {
	g := shape("murmuration", animal)
	g.Morphs = make([]gfx.MorphTarget, 3)
	for range count {
		var center v3
		for {
			center = v3{r.between(-1, 1), r.between(-1, 1), r.between(-1, 1)}
			if center.LenSqr() <= 1 {
				break
			}
		}
		center = v3{center[0] * 5.4, center[1] * 3.7, center[2] * 5}
		size := r.between(.32, .50)
		pose := yaw(r.between(-.32, .32)).Mul4(roll(r.between(-.38, .38))).Mul4(uniform(size))
		phase, drift := r.between(0, tau), r.between(0, tau)
		base := uint32(len(g.Vertices) / 12)
		n := pose.Mul4x1(up.Vec4(0)).Vec3().Normalize()
		travel := v3{.78 * sin(drift), .69 * cos(drift), .58 * sin(drift+1.2)}
		// At this distance the projected width is only a few pixels. The
		// shoulders are shared by the swept wings, breast and pointed tail.
		for i, q := range [...]v3{
			{0, 0, -.65}, {-.21, .05, -.23}, {.21, .05, -.23}, {0, -.08, .76},
			{-1.24, .14, .18}, {1.24, .14, .18},
		} {
			loc := center.Add(pose.Mul4x1(q.Vec4(0)).Vec3())
			g.Vertices = append(g.Vertices, loc[0], loc[1], loc[2], n[0], n[1], n[2], 0, 0, 1, 0, 0, 1)
			vertex := base + uint32(i)
			if i >= 4 {
				for k, amplitude := range [...]float32{sin(phase), cos(phase)} {
					target := &g.Morphs[k]
					target.Vertices = append(target.Vertices, vertex)
					target.Position = append(target.Position, n.Mul(.83*size*amplitude))
				}
			}
			target := &g.Morphs[2]
			target.Vertices = append(target.Vertices, vertex)
			target.Position = append(target.Position, travel)
		}
		for _, idx := range [...]uint32{0, 1, 2, 1, 3, 2, 1, 4, 3, 2, 3, 5} {
			g.Indices = append(g.Indices, base+idx)
		}
	}
	return g
}

func (v *view) setupSwarm(seed uint64, count int) error {
	if count == 0 {
		return nil
	}
	m, err := v.r.CreateMaterial(&gfx.MaterialDesc{
		Label: "sky flock", DoubleSided: true,
		Params: gfx.MaterialParams{BaseColor: rgb(0x26364b).Vec4(1), Roughness: .73},
	})
	if err != nil {
		return err
	}
	r := rng(seed ^ 0x5a37)
	full := v.upload(swarmMesh(r, min(birdsPerChunk, count)))
	v.swarm.material = m
	for remaining := count; remaining > 0; remaining -= birdsPerChunk {
		mesh := full
		if remaining < birdsPerChunk && remaining < count {
			mesh = v.upload(swarmMesh(r, remaining))
		}
		// A bell-shaped cross section with a few outliers at the edge.
		offset := func() float32 { return r.Float32() + r.Float32() + r.Float32() - 1.5 }
		v.swarm.chunks = append(v.swarm.chunks, swarmChunk{
			mesh: mesh, u: r.between(-1, 1), across: offset(), rise: offset(), depth: offset(),
			phase: r.between(0, tau), rate: r.between(19, 29), fork: float32(1 - 2*r.IntN(2)),
		})
	}
	return v.err
}

// Evaluate the shared path at a fixed number of points. Each slice is a
// cross section of the flock. The delay propagates turns along its length,
// so the tail can still be rising as the front dives back through it.
const flowSteps = 96

type flowSlice struct {
	spine, across, rise, depth, split v3
	heading, pitch, bank              float32
}

func flowAt(t, u float32) flowSlice {
	q := t - 3.6*u
	a, b := .57*q+.84, .89*q+.35
	// The front doubles back on itself when its side speed overtakes
	// the spacing between followers. Depth separates the overlapping arcs.
	spine := v3{39*u + 25*sin(a) + 6*sin(b+.7), 31 + 11*sin(b) + 5*sin(1.57*q+.4), -111 + 15*cos(a) + 10*u + 6*sin(b)}
	vx := 14.25*cos(a) + 5.34*cos(b+.7)
	vy := 9.79*cos(b) + 7.85*cos(1.57*q+.4)
	vz := -8.55*sin(a) + 5.34*cos(b) - 9
	angle := .85*q + .52*sin(1.1*q)
	sn, cs := sin(angle), cos(angle)
	taper := 1 - .61*u*u
	width := taper * (15 + 5*cos(b-.6))
	// A rolling sheet looks alternately like a thin dark streak and a
	// broad translucent fan. The two branches open and close continuously.
	separation := ramp(.05, .94, sin(.73*q-1.54))
	return flowSlice{
		spine:   spine,
		across:  v3{width * .5, width * sn, width * cs},
		rise:    v3{2, 4.6 * cs, -4.6 * sn}.Mul(taper),
		depth:   v3{5.3 * taper, 1, 6.2 * taper},
		split:   v3{4 * cos(b), 11.5, 6 * sin(b)}.Mul(separation * taper),
		heading: float32(math.Atan2(float64(-vx), float64(-vz))),
		pitch:   float32(math.Atan2(float64(vy), math.Sqrt(float64(vx*vx+vz*vz)))),
		bank:    .77*sin(a) + .41*sin(b+.7),
	}
}

func (f *flowSlice) position(c *swarmChunk) v3 {
	return f.spine.Add(f.across.Mul(c.across)).Add(f.rise.Mul(c.rise)).Add(f.depth.Mul(c.depth)).Add(f.split.Mul(c.fork))
}

// Interpolate through the back of the turn without spinning a full
// revolution when the velocity crosses the atan2 branch cut.
func turnAngle(a, b, fraction float32) float32 {
	delta := b - a
	if delta > math.Pi {
		delta -= tau
	} else if delta < -math.Pi {
		delta += tau
	}
	return a + delta*fraction
}

func (s *murmuration) appendTo(p *gfx.FramePacket, seconds float64, center v3) {
	if len(s.chunks) == 0 {
		return
	}
	t := float32(math.Mod(seconds, 100*tau))
	var flow [flowSteps + 1]flowSlice
	for i := range flow {
		flow[i] = flowAt(t, 2*float32(i)/flowSteps-1)
	}
	for i := range s.chunks {
		c := &s.chunks[i]
		pos := (c.u + 1) * (flowSteps / 2)
		j := min(int(pos), flowSteps-1)
		f, g := &flow[j], &flow[j+1]
		fraction := pos - float32(j)
		offset := f.position(c).Mul(1 - fraction).Add(g.position(c).Mul(fraction))
		heading := turnAngle(f.heading, g.heading, fraction) + .17*c.across
		elevation := mix(f.pitch, g.pitch, fraction) + .1*c.rise
		bank := mix(f.bank, g.bank, fraction) + .19*c.depth
		model := yaw(heading).Mul4(pitch(elevation)).Mul4(roll(bank))
		model.SetCol(3, center.Add(offset).Vec4(1))
		beat := float32(math.Mod(seconds*float64(c.rate), tau)) + c.phase
		drift := sin(t*1.54 + c.phase)
		activity := .68 + .29*drift
		weights := p.AddMorphs([]float32{activity * cos(beat), activity * sin(beat), drift})
		p.Instances = append(p.Instances, gfx.Instance{Mesh: c.mesh, Material: s.material, Transform: model, Color: white.Vec4(1), Morphs: weights})
	}
}
