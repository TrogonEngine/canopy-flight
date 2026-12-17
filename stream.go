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

// The horizon overlaps the streamed terrain. Near a coast, keep a matching
// 8 m grid through the overlap and sample the same depths for distant surf.
type shelf [81][41]float32

func (b *shelf) bed(x, z float32) float32 {
	u, w := clamp(x/8+20, 0, 40), clamp(z/8, 0, 80)
	i, j := min(39, int(u)), min(79, int(w))
	row := func(n int) float32 { return mix(b[n][i], b[n][i+1], u-float32(i)) }
	h := mix(row(j), row(j+1), w-float32(j))
	return mix(h, -20, clamp(max((abs(x)-120)/40, (z-540)/100), 0, 1))
}

// Anchor every sample to a route lattice. Overlapping horizon windows
// generate identical crowns, even when a saved flight starts mid-window.
func (a *atlas) distantForest(g *grove, seed uint64, plants nursery) ([]gfx.Instance, error) {
	out := make([]gfx.Instance, 0, 14000)
	for row := -4; row*8 < firstBandEnd+8*strip; row++ {
		key := g.number*4 + int64(row)
		r := rng(seed + uint64(key)*0x9e3779b97f4a7c15)
		for col := -64; col <= 64; col++ {
			x := float32(col*8) + r.between(-3.5, 3.5)
			// Keep the same fractional position when the window shifts.
			jitter := float32(r.IntN(7169)-3584) / 1024
			z := -float32(row*8) + jitter
			size, angle := r.between(10, 19), r.between(0, tau)
			width := size * r.between(.76, 1.16)
			color := r.choose(0x488959, 0x649e54, 0x8ba94b, 0x3e9073, 0x519552, 0x347964)
			variant := 0
			if width > size*1.03 {
				variant = 1
			}
			var h float32
			if g.shelf == nil {
				root, ny, light := g.ridgeRoot(x, -z)
				if ny < .58 {
					continue
				}
				size *= .42 + .58*ramp(.58, .87, ny)
				width *= .3 + .7*ramp(.58, .87, ny)
				color = color.Mul(light)
				h = root
			} else {
				distance := float64(key*8) - float64(jitter)
				ground, err := a.height(distance, float64(x))
				if err != nil {
					return nil, err
				}
				h = ground + a.relief(float64(x), distance, ground)
			}
			if h < 1.45 {
				continue
			}
			t := at(v3{x, h, z}).Mul4(yaw(angle)).Mul4(scale(width, size, width))
			out = append(out, gfx.Instance{Mesh: plants.stand, Material: plants.canopyMat[variant], Transform: t, Color: color.Vec4(1)})
		}
	}
	return out, nil
}

type grove struct {
	stands             []gfx.Instance
	shelf              *shelf
	seascape           bool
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
			color := rgb(0x234c31)
			if g.samples[j][i] < 1.45 {
				color = rgb(0xd7b376)
			}
			g.ground.quad(point(i, j), point(i+1, j), point(i+1, j+1), point(i, j+1), color, true)
		}
	}
	if first || n%8 == 0 {
		if g.samples[0][10] >= 110 {
			if err := a.mountains(g, start); err != nil {
				return nil, err
			}
		} else if err := a.coastalHorizon(g, start); err != nil {
			return nil, err
		}
		if plants.groupDistant {
			var err error
			g.stands, err = a.distantForest(g, l.seed, plants)
			if err != nil {
				return nil, err
			}
		}
	}
	plants.populate(g, l)
	if plants.groupDistant && g.trees > 0 {
		// The aggregate represents foliage only. Keep the original tree and
		// terrain records independent of the view and the active detail level.
		crowns := make([]gfx.Instance, 0, g.trees)
		beach := g.samples[0][10] < 110
		for _, in := range g.far {
			// A beach exposes the bases of palms even at a distance.
			if beach && (in.Mesh == plants.palmTrunk || in.Mesh == plants.palmFar) {
				g.grouped = append(g.grouped, in)
			} else if in.Mesh == plants.simple || in.Mesh == plants.palmFar {
				crowns = append(crowns, in)
			}
		}
		groups, err := render.ClusterFoliage(crowns, 10, plants.simple, plants.broad)
		if err != nil {
			return nil, err
		}
		g.grouped = append(g.grouped, groups...)
	}
	return g, nil
}

type region struct {
	*grove
	groundID, horizonID gfx.MeshID
	cell                *render.StaticCell
}

const ahead = 7

const (
	standRange   = 718
	standBand    = 64
	firstBandEnd = 724 // Between the jittered rows centred at 720 and 728 m.
)

// Rows are generated in forward order. Keep the initial visible forest
// together and index the next 256 metres in bands. This avoids copying
// thousands of out-of-range instances into the frame at a window change.
func (v *view) indexStands(stands []gfx.Instance) ([]*render.StaticBatch, error) {
	if len(stands) == 0 {
		return nil, nil
	}
	batches := make([]*render.StaticBatch, 0, 1+8*strip/standBand)
	for limit := float32(firstBandEnd); limit <= firstBandEnd+8*strip; limit += standBand {
		end := 0
		for end < len(stands) && -stands[end].Transform[14] < limit {
			end++
		}
		batch, err := v.r.NewStaticBatch(stands[:end])
		if err != nil {
			return nil, err
		}
		batches = append(batches, batch)
		stands = stands[end:]
	}
	return batches, nil
}

type stream struct {
	stands      []*render.StaticBatch
	shelf       *shelf
	hasSea      bool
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
		// Distance-based blends keep resumed captures consistent
		// as a continuous flight, without serializing camera history.
		var levels []render.CellLOD
		if len(g.far) > 0 {
			levels = append(levels, render.CellLOD{Near: 34, Far: 49, CrossFade: true, Instances: g.far})
		}
		if len(g.grouped) > 0 {
			levels = append(levels, render.CellLOD{Near: 95, Far: 117, CrossFade: true, Instances: g.grouped})
		}
		if len(g.near) > 0 {
			levels = append(levels, render.CellLOD{Near: 142, Far: 166, CrossFade: true})
		}
		var err error
		reg.cell, err = v.r.NewStaticCell(g.near, levels...)
		if err != nil {
			return err
		}
		reg.cell.ShadowLOD = true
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
			stands, err := v.indexStands(g.stands)
			if err != nil {
				return err
			}
			s.shelf, s.stands = g.shelf, stands
			g.stands = nil
			s.hasSea = g.seascape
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

// Even if the producer stalls, keep the next unloaded strip beyond
// the 185 metre landscape cutoff.
func (s *stream) limit() float64 { return float64((s.active[len(s.active)-1].number - 5) * strip) }
func (v *view) landscape(p *gfx.FramePacket, d float64) error {
	s := &v.stream
	if s.horizon != 0 {
		ridge := v.instance(s.horizon, at(v3{0, 0, float32(d - float64(s.horizonBase*strip))}), white)
		ridge.Color[3] = float32(math.Mod(d, 10000))
		p.Instances = append(p.Instances, ridge)
		shift := float32(d - float64(s.horizonBase*strip))
		first := len(p.Instances)
		for i, batch := range s.stands {
			if i > 0 && standRange+shift <= float32(firstBandEnd+(i-1)*standBand) {
				break
			}
			if err := v.r.AppendStaticAt(p, batch, v3{0, 0, shift}); err != nil {
				return err
			}
		}
		// Only inspect the visible leaves of the spatial index.
		write := first
		for i := first; i < len(p.Instances); i++ {
			in := &p.Instances[i]
			x, z := abs(in.Transform[12]), -in.Transform[14]
			near := max((x-47)/32, (z-113)/49)
			far := min((500-x)/110, (standRange-z)/125)
			weight := clamp(min(near, far), 0, 1)
			if weight <= 0 {
				continue
			}
			if weight < 1 {
				// Taper the outer silhouette into the slope without a
				// stippled outline against the sky.
				fade := 1 - weight*weight*(3-2*weight)
				in.Transform[13] -= in.Transform[5] * 1.12 * fade
			}
			if write != i {
				p.Instances[write] = *in
			}
			write++
		}
		p.Instances = p.Instances[:write]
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
		ground := v.instance(g.groundID, at(shift), white)
		ground.Color[3] = float32(math.Mod(d, 10000))
		p.Instances = append(p.Instances, ground)
		cells = append(cells, render.CellPlacement{Cell: g.cell, Offset: shift})
	}
	_, err := v.r.AppendCells(p, cells)
	return err
}

func (a *atlas) coastalHorizon(g *grove, start float64) error {
	g.horizon = shape("distant ridges", rock)
	var line [133]v3
	g.shelf = new(shelf)
	tint := rgb(0xd7b376)
	for j := range 116 {
		z := float64(min(j, 80)*8 + max(0, j-80)*40)
		var previous v3
		for i := range line {
			u := min(20, max(-20, i-66))
			x := float64(u*8 + (i-66-u)*40)
			h, err := a.height(start+z, x)
			if err != nil {
				return err
			}
			g.seascape = g.seascape || h < 1.5
			if j <= 80 && i >= 46 && i <= 86 {
				g.shelf[j][i-46] = h
			}
			drop := mix(.015, .75, clamp((h-2)/30, 0, 1))
			p := v3{float32(x), h + a.relief(x, start+z, h) - float32((x*x+z*z)/(2*radius)) - drop, -float32(z)}
			if i > 0 && j > 0 {
				g.horizon.quad(previous, line[i], p, line[i-1], tint, true)
			}
			previous = line[i]
			line[i] = p
		}
	}
	return nil
}
