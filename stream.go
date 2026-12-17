package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
)

type grove struct {
	number             int64
	samples            [5][21]float32
	near, far, grouped []gfx.Instance
	trees              int
	ground, horizon    *geometry
}

func (g *grove) height(x, fwd float32) float32 {
	u, w := clamp(x/8+10, 0, 20), clamp(fwd/8, 0, 4)
	i, j := min(19, int(u)), min(3, int(w))
	row := func(n int) float32 { return mix(g.samples[n][i], g.samples[n][i+1], u-float32(i)) }
	return mix(row(j), row(j+1), w-float32(j))
}

func (a *atlas) generate(n int64, l valley, plants nursery, first bool) (*grove, error) {
	g := &grove{number: n, ground: shape("Serra do Mar", rock)}
	start := float64(n * strip)
	for j := range g.samples {
		for i := range g.samples[j] {
			h, err := a.height(start+float64(j*8), float64((i-10)*8))
			if err != nil {
				return nil, err
			}
			g.samples[j][i] = h
		}
	}
	point := func(i, j int) v3 { return v3{float32((i - 10) * 8), g.samples[j][i], -float32(j * 8)} }
	for j := range 4 {
		for i := range 20 {
			g.ground.quad(point(i, j), point(i+1, j), point(i+1, j+1), point(i, j+1), rgb(0x234c31), true)
		}
	}
	if first || n%8 == 0 {
		// Distant ridges use the same elevations at the native sample spacing.
		g.horizon = shape("distant ridges", rock)
		var line [101]v3
		for j := range 52 {
			z := float64(j * 40)
			var previous v3
			for i := range line {
				x := float64((i - 50) * 40)
				h, err := a.height(start+z, x)
				if err != nil {
					return nil, err
				}
				p := v3{float32(x), max(0, h) - float32((x*x+z*z)/(2*radius)) - .75, -float32(z)}
				if i > 0 && j > 0 {
					g.horizon.quad(previous, line[i], p, line[i-1], rgb(0x185849), true)
				}
				previous = line[i]
				line[i] = p
			}
		}
	}
	plants.populate(g, l)
	if plants.groupDistant && g.trees > 0 {
		// The aggregate represents foliage only. Keep the original tree and
		// terrain records independent of the view and the active detail level.
		crowns := make([]gfx.Instance, 0, g.trees)
		for _, in := range g.far {
			if in.Mesh == plants.simple || in.Mesh == plants.palmFar {
				crowns = append(crowns, in)
			}
		}
		var err error
		g.grouped, err = render.ClusterFoliage(crowns, 10, plants.simple, plants.broad)
		if err != nil {
			return nil, err
		}
	}
	return g, nil
}

type region struct {
	*grove
	groundID, horizonID gfx.MeshID
	cell                *render.StaticCell
}

const ahead = 7

type stream struct {
	cancel      context.CancelFunc
	done        chan struct{}
	queue       chan *grove
	failure     error // written before the worker closes queue
	active      []region
	horizon     gfx.MeshID
	horizonBase int64
}

func (s *stream) start(a *atlas, l valley, n nursery, start float64) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.done, s.queue = cancel, make(chan struct{}), make(chan *grove, 4)
	a.ctx = ctx
	go func() {
		defer close(s.done)
		defer close(s.queue)
		base := int64(math.Floor(start / strip))
		for i := base - 1; ; {
			if ctx.Err() != nil {
				return
			}
			chunk, err := a.generate(i, l, n, i == base)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				if errors.Is(err, errCoverage) {
					s.failure = err
					return
				}
				fmt.Fprintln(os.Stderr, "Terrain ahead unavailable, retrying in five seconds.", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
				continue
			}
			select {
			case <-ctx.Done():
				return
			case s.queue <- chunk:
				i++
			}
		}
	}()
}
func (s *stream) close() { s.cancel(); <-s.done }

func (s *stream) load(v *view, d float64, wait bool) error {
	current := int64(math.Floor(d / strip))
receive:
	for len(s.active) == 0 || s.active[len(s.active)-1].number < current+ahead {
		var g *grove
		if wait {
			select {
			case g = <-s.queue:
			case <-time.After(18 * time.Second):
				return fmt.Errorf("waiting for geographic terrain timed out")
			}
		} else {
			select {
			case g = <-s.queue:
			default:
				break receive
			}
		}
		if g == nil {
			if wait {
				return s.failure
			}
			fmt.Fprintln(os.Stderr, "Flight will stop at the last available terrain.", s.failure)
			s.queue = nil
			break receive
		}
		reg := region{grove: g, groundID: v.upload(g.ground)}
		if g.horizon != nil {
			reg.horizonID = v.upload(g.horizon)
		}
		if v.err != nil {
			return v.err
		}
		// Equal thresholds ensure a resumed capture picks the same level
		// as a continuous flight, without serializing camera history.
		var levels []render.CellLOD
		if len(g.far) > 0 {
			levels = append(levels, render.CellLOD{Near: 40, Far: 40, Instances: g.far})
		}
		if len(g.grouped) > 0 {
			levels = append(levels, render.CellLOD{Near: 106, Far: 106, Instances: g.grouped})
		}
		var err error
		reg.cell, err = v.r.NewStaticCell(g.near, levels...)
		if err != nil {
			return err
		}
		g.ground, g.horizon, g.near, g.far, g.grouped = nil, nil, nil, nil, nil
		s.active = append(s.active, reg)
	}
	for len(s.active) > 0 && s.active[0].number < current-1 {
		if err := v.r.DestroyMesh(s.active[0].groundID); err != nil {
			return err
		}
		s.active[0] = region{}
		s.active = s.active[1:]
	}
	for i := range s.active {
		g := &s.active[i]
		if g.horizonID != 0 && g.number <= current {
			if s.horizon != 0 {
				if err := v.r.DestroyMesh(s.horizon); err != nil {
					return err
				}
			}
			s.horizon, s.horizonBase = g.horizonID, g.number
			g.horizonID = 0
		}
	}
	return nil
}

func (s *stream) ground(x float32, d float64) float32 {
	n := int64(math.Floor(d / strip))
	k := min(int64(len(s.active)-1), max(0, n-s.active[0].number))
	return s.active[k].height(x, float32(d-float64(s.active[k].number*strip)))
}
func (s *stream) limit() float64 { return float64((s.active[len(s.active)-1].number - 3) * strip) }
func (v *view) landscape(p *gfx.FramePacket, d float64) error {
	s := &v.stream
	if s.horizon != 0 {
		p.Instances = append(p.Instances, v.instance(s.horizon, at(v3{0, 0, float32(d - float64(s.horizonBase*strip))}), white))
	}
	var placements [ahead + 2]render.CellPlacement
	cells := placements[:0]
	for i := range s.active {
		g := &s.active[i]
		z := float32(d - float64(g.number*strip))
		if z > 48 || z < -185 {
			continue
		}
		shift := v3{0, 0, z}
		p.Instances = append(p.Instances, v.instance(g.groundID, at(shift), white))
		cells = append(cells, render.CellPlacement{Cell: g.cell, Offset: shift})
	}
	_, err := v.r.AppendCells(p, cells)
	return err
}
