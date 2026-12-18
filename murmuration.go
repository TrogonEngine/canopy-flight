package main

import (
	"github.com/trogonengine/core/contracts/gfx"
)

const (
	birdsPerChunk  = 128
	maxMurmuration = 1_000_000
)

type swarmChunk struct {
	mesh                                gfx.MeshID
	u, across, rise, depth, phase, rate float32
}

type murmuration struct {
	chunks   []swarmChunk
	material gfx.MaterialID
}

// Each mesh holds a cloud of birds, reused across the flight. Two pairs
// of blend shapes encode sin(t+phase) and cos(t+phase) per bird. This
// gives independent wing strokes and internal drift without streaming
// vertices, palettes or individual bird transforms each frame.
func swarmMesh(r random, count int) *geometry {
	g := shape("murmuration", animal)
	g.Morphs = make([]gfx.MorphTarget, 4)
	for range count {
		var center v3
		for {
			center = v3{r.between(-1, 1), r.between(-1, 1), r.between(-1, 1)}
			if center.LenSqr() <= 1 {
				break
			}
		}
		center = v3{center[0] * 7, center[1] * 4, center[2] * 6}
		size := r.between(.36, .56)
		pose := yaw(r.between(-.45, .45)).Mul4(roll(r.between(-.48, .48))).Mul4(uniform(size))
		phase, drift := r.between(0, tau), r.between(0, tau)
		base := uint32(len(g.Vertices) / 12)
		// A pointed head, a split wing with swept tips and a tapered tail.
		for i, q := range [...]v3{
			{0, 0, -.68}, {-.18, 0, -.14}, {.18, 0, -.14}, {0, .16, .14}, {0, 0, .89},
			{-.68, .13, -.27}, {-.65, .14, .22}, {-1.24, .1, .20},
			{.68, .13, -.27}, {.65, .14, .22}, {1.24, .1, .20},
		} {
			loc := center.Add(pose.Mul4x1(q.Vec4(0)).Vec3())
			n := pose.Mul4x1(up.Vec4(0)).Vec3().Normalize()
			g.Vertices = append(g.Vertices, loc[0], loc[1], loc[2], n[0], n[1], n[2], 0, 0, 1, 0, 0, 1)
			wing := max(0, abs(q[0])-.18)
			beat := phase - wing*.74
			for k, delta := range [...]v3{
				n.Mul(wing * size * .74 * sin(beat)), n.Mul(wing * size * .74 * cos(beat)),
				{.76 * sin(drift), .62 * cos(drift), .39 * sin(drift)},
				{.76 * cos(drift), -.62 * sin(drift), .39 * cos(drift)},
			} {
				if k < 2 && wing == 0 {
					continue
				}
				target := &g.Morphs[k]
				target.Vertices = append(target.Vertices, base+uint32(i))
				target.Position = append(target.Position, delta)
			}
		}
		for _, idx := range [...]uint32{0, 1, 3, 0, 3, 2, 1, 4, 3, 3, 4, 2, 1, 5, 6, 1, 6, 3, 5, 7, 6, 2, 3, 9, 2, 9, 8, 8, 9, 10} {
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
		Params: gfx.MaterialParams{BaseColor: rgb(0x344354).Vec4(1), Roughness: .73},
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
		v.swarm.chunks = append(v.swarm.chunks, swarmChunk{mesh, r.between(-1, 1), offset(), offset(), offset(), r.between(0, tau), r.between(15, 24)})
	}
	return v.err
}

// Sample three travelling curves. Neighbouring chunks turn and compress
// together. The tangent steers each group through the bend.
func (s *murmuration) appendTo(p *gfx.FramePacket, t float32, center v3) {
	for i, c := range s.chunks {
		band := float32(i % 3)
		phase := 1.85*band + .53*t
		a := 2.9*c.u - phase
		b := 1.6*c.u + .72*phase
		width := 1.15 - .48*c.u*c.u + .31*cos(b)
		offset := v3{
			46*c.u + 14*sin(phase) + 13*c.across*width,
			18 + band*7 + 8*sin(a) + 5*cos(b) + 8*c.rise*width,
			-86 - 29*band + 13*cos(a) - 17*sin(b) + 13*c.depth,
		}
		bank := .51*cos(a) - .24*sin(b) + .16*sin(t+c.phase)
		heading := .87*sin(a) + .52*cos(b) + .21*c.across
		model := at(center.Add(offset)).Mul4(yaw(heading)).Mul4(roll(bank))
		beat := t*c.rate + c.phase
		drift := t*1.34 + c.phase
		activity := .72 + .26*sin(2.6*t+c.phase)
		weights := p.AddMorphs([]float32{activity * cos(beat), activity * sin(beat), cos(drift), sin(drift)})
		tint := float32(.76) + .23*cos(c.phase)
		p.Instances = append(p.Instances, gfx.Instance{Mesh: c.mesh, Material: s.material, Transform: model, Color: white.Mul(tint).Vec4(1), Morphs: weights})
	}
}
