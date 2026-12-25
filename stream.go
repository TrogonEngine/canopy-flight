package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"time"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

// The horizon overlaps the streamed terrain. Near a coast, keep a matching
// 8 m grid through the overlap and sample the same depths for distant surf.
const shelfBehind = ridgeBehind

type shelf [shelfBehind + 81][41]float32

func (b *shelf) bed(x, z float32) float32 {
	u, w := clamp(x/8+20, 0, 40), clamp(z/8+shelfBehind, 0, shelfBehind+80)
	i, j := min(39, int(u)), min(len(b)-2, int(w))
	row := func(n int) float32 { return mix(b[n][i], b[n][i+1], u-float32(i)) }
	h := mix(row(j), row(j+1), w-float32(j))
	return mix(h, -20, clamp(max((abs(x)-120)/40, (z-540)/100, (-z-400)/112), 0, 1))
}

// Anchor every sample to a route lattice. Overlapping horizon windows
// generate identical crowns, even when a saved flight starts mid-window.
func (a *atlas) distantForest(g *grove, seed uint64, plants nursery) ([]gfx.Instance, error) {
	const first, last = -standRear/8 - 1, (standRange + 8*strip + 4) / 8
	const halfWidth = 64
	const capacity = (last - first + 1) * (2*halfWidth + 1)
	out := g.stands
	if cap(out) < capacity || len(out) != 0 {
		out = make([]gfx.Instance, 0, capacity)
	}
	for row := first; row <= last; row++ {
		if err := a.yieldTerrain(); err != nil {
			return nil, err
		}
		key := g.number*4 + int64(row)
		r := rng(seed + uint64(key)*0x9e3779b97f4a7c15)
		for col := -halfWidth; col <= halfWidth; col++ {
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

func (a *atlas) generate(n int64, l valley, plants nursery, withHorizon bool) (*grove, error) {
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
	if withHorizon {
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
			} else if plants.branchMat != 0 && in.Material == plants.branchMat {
				crowns = append(crowns, branchBounds(in))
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

// A ridge grid has fixed topology. Only its vertex data and trees change.
// Return at most one complete set to the producer without waiting on it.
type ridgeStorage struct {
	mesh  *geometry
	trees []gfx.Instance
}

type region struct {
	upload  *render.MeshUpload
	recycle chan<- ridgeStorage
	storage ridgeStorage
	*grove
	groundID, horizonID gfx.MeshID
	cell                *render.StaticCell
	batches             []*render.StaticBatch
}

// The side cameras can look back across the corridor. Both ends of
// the resident window cover the final foliage fade (166 m).
var terrainWindow = render.StripWindow{Size: strip, Behind: 185, Ahead: 185, Prefetch: 1}

const standRange = 718
const standRear = 480

type stream struct {
	recycled    chan ridgeStorage
	stands      []*render.StaticBatch
	shelf       *shelf
	hasSea      bool
	cancel      context.CancelFunc
	done        chan struct{}
	queue       chan *grove
	failure     error // written before the worker closes queue
	active      []region
	placements  []render.CellPlacement
	horizon     gfx.MeshID
	horizonBase int64
}

// yieldTerrain lets the browser present and process input between small
// batches of prefetched terrain rows. Gosched alone cannot return to JS.
func (a *atlas) yieldTerrain() error {
	if runtime.GOOS == "js" && !a.yieldAt.IsZero() && time.Now().After(a.yieldAt) {
		time.Sleep(time.Millisecond)
		a.yieldAt = time.Now().Add(2 * time.Millisecond)
		return a.ctx.Err()
	}
	return nil
}

func (s *stream) start(a *atlas, l valley, n nursery, start float64) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel, s.done, s.queue = cancel, make(chan struct{}), make(chan *grove, 4)
	s.recycled = make(chan ridgeStorage, 1)
	a.recycled = s.recycled
	a.ctx = ctx
	go func() {
		defer close(s.done)
		defer close(s.queue)
		window := terrainWindow.At(start)
		for i := window.First; ; {
			if ctx.Err() != nil {
				return
			}
			horizon := i == window.Current || i > window.Current && i%8 == 0
			if runtime.GOOS == "js" && i > window.Last {
				a.yieldAt = time.Now().Add(2 * time.Millisecond)
			}
			chunk, err := a.generate(i, l, n, horizon)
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
func (s *stream) close() {
	s.cancel()
	<-s.done
	for i := range s.active {
		if u := s.active[i].upload; u != nil {
			u.Cancel()
		}
	}
}

// A prefetched ridge has seven strips of lead time. Validate it on a
// separate frame, then transfer a bounded amount per frame. If the camera
// catches up, finish before switching the visible ridge and its forest.
func (g *region) stepHorizon(r *render.Renderer, urgent bool) error {
	if g.upload == nil {
		u, err := r.BeginMeshUpload(&g.horizon.MeshData)
		if err != nil {
			return err
		}
		g.upload = u
		g.horizon = nil
		if !urgent {
			return nil
		}
	}
	budget := 512 << 10
	if urgent {
		budget = math.MaxInt
	}
	id, err := g.upload.Step(budget)
	if err != nil {
		return err
	}
	if id != 0 {
		g.horizonID = id
		g.upload = nil
	}
	return nil
}

func (s *stream) load(v *view, d float64, wait bool) error {
	window := terrainWindow.At(d)
	loaded := false
receive:
	for len(s.active) == 0 || s.active[len(s.active)-1].number < window.Last {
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
			if g.shelf == nil {
				reg.storage = ridgeStorage{mesh: g.horizon, trees: g.stands[:0]}
				reg.recycle = s.recycled
			}
			if runtime.GOOS != "js" || wait || g.number <= window.Current {
				reg.horizonID = v.upload(g.horizon)
				g.horizon = nil
			}
		}
		if v.err != nil {
			return v.err
		}
		// Distance-based blends keep resumed captures consistent
		// as a continuous flight, without serializing camera history.
		var levels []render.CellLOD
		if len(g.far) > 0 {
			near, far := float32(39), float32(54)
			if v.fast {
				near, far = 24, 39
			}
			// From offshore the camera sees the entire understory against
			// bright sand. Keep it through the side camera's long sightline.
			if g.samples[0][10] < 110 {
				near, far = 70, 91
				if v.fast {
					near, far = 54, 73
				}
			}
			levels = append(levels, render.CellLOD{Near: near, Far: far, CrossFade: true, Instances: g.far})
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
		reg.cell.PivotLOD = true
		g.ground, g.near, g.far, g.grouped = nil, nil, nil, nil
		loaded = true
		s.active = append(s.active, reg)
	}
	for len(s.active) > 0 && s.active[0].number < window.First {
		if err := v.r.DestroyMesh(s.active[0].groundID); err != nil {
			return err
		}
		if u := s.active[0].upload; u != nil {
			u.Cancel()
		}
		s.active[0] = region{}
		s.active = s.active[1:]
	}
	for i := range s.active {
		g := &s.active[i]
		if g.horizon != nil || g.upload != nil {
			urgent := wait || g.number <= window.Current
			if loaded && !urgent {
				continue
			}
			if err := g.stepHorizon(v.r, urgent); err != nil {
				return err
			}
			if !urgent {
				continue
			}
		}
		if g.horizonID == 0 {
			continue
		}
		// A horizon can contain over 23,000 trees. Build one spatial
		// index per frame while the next horizon is still out of sight.
		// Keep the previous forest active until the whole set is ready.
		if g.number > window.Current {
			if runtime.GOOS == "js" && !wait && len(g.stands) > 0 {
				if err := g.prepareStands(v.r, min(512, len(g.stands))); err != nil {
					return err
				}
			}
			continue
		}
		if len(g.stands) > 0 || len(g.batches) == 0 {
			if err := g.prepareStands(v.r, len(g.stands)); err != nil {
				return err
			}
		}
		if s.horizon != 0 {
			if err := v.r.DestroyMesh(s.horizon); err != nil {
				return err
			}
		}
		s.shelf, s.stands = g.shelf, g.batches
		g.batches = nil
		s.hasSea = g.seascape
		s.horizon, s.horizonBase = g.horizonID, g.number
		g.horizonID = 0
	}
	return nil
}

func (g *region) prepareStands(r *render.Renderer, n int) error {
	batch, err := r.NewStaticBatch(g.stands[:n])
	if err != nil {
		return err
	}
	g.batches = append(g.batches, batch)
	g.stands = g.stands[n:]
	if len(g.stands) == 0 {
		g.stands = nil
		// CreateMesh has consumed the grid and NewStaticBatch has now
		// copied the final tree. The producer can safely overwrite both.
		select {
		case g.recycle <- g.storage:
		default:
		}
		g.storage, g.recycle = ridgeStorage{}, nil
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
func (s *stream) limit() float64 { return terrainWindow.ForwardLimit(s.active[len(s.active)-1].number) }
func (v *view) landscape(p *gfx.FramePacket, d float64) error {
	s := &v.stream
	if s.horizon != 0 {
		ridge := v.instance(s.horizon, at(v3{0, 0, float32(d - float64(s.horizonBase*strip))}), white)
		ridge.Color[3] = float32(math.Mod(d, 10000))
		p.Instances = append(p.Instances, ridge)
		shift := float32(d - float64(s.horizonBase*strip))
		first := len(p.Instances)
		lo := v3{-500, -math.MaxFloat32, -standRange}
		hi := v3{500, math.MaxFloat32, standRear}
		for _, batch := range s.stands {
			if err := v.r.AppendStaticRange(p, batch, v3{0, 0, shift}, lo, hi); err != nil {
				return err
			}
		}
		// Only inspect the visible leaves of the spatial index.
		write := first
		for i := first; i < len(p.Instances); i++ {
			in := &p.Instances[i]
			x, z := abs(in.Transform[12]), -in.Transform[14]
			near := max((x-47)/32, (abs(z)-113)/49)
			far := min((500-x)/110, (standRange-z)/125, (standRear+z)/125)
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
	window := terrainWindow.At(d)
	cells := s.placements[:0]
	for i := range s.active {
		g := &s.active[i]
		if g.number < window.DrawFirst || g.number > window.DrawLast {
			continue
		}
		shift := v3{0, 0, float32(d - float64(g.number*strip))}
		ground := v.instance(g.groundID, at(shift), white)
		ground.Color[3] = float32(math.Mod(d, 10000))
		p.Instances = append(p.Instances, ground)
		cells = append(cells, render.CellPlacement{Cell: g.cell, Offset: shift})
	}
	s.placements = cells
	_, err := v.r.AppendCells(p, cells)
	return err
}

func (a *atlas) coastalHorizon(g *grove, start float64) error {
	g.horizon = shape("distant ridges", rock)
	var line [133]v3
	g.shelf = new(shelf)
	tint := rgb(0xd7b376)
	for j := -shelfBehind; j < 116; j++ {
		if err := a.yieldTerrain(); err != nil {
			return err
		}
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
				g.shelf[shelfBehind+j][i-46] = h
			}
			drop := mix(.015, .75, clamp((h-2)/30, 0, 1))
			p := v3{float32(x), h + a.relief(x, start+z, h) - float32((x*x+z*z)/(2*radius)) - drop, -float32(z)}
			if i > 0 && j > -shelfBehind {
				g.horizon.quad(previous, line[i], p, line[i-1], tint, true)
			}
			previous = line[i]
			line[i] = p
		}
	}
	return nil
}
