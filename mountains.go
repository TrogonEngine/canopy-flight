package main

import (
	"math"

	"github.com/trogonengine/trogon/render"
)

func ramp(a, b, x float32) float32 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

func (a *atlas) relief(x, z float64, h float32) float32 {
	// Keep the measured flight corridor and coastline untouched. The
	// same offset drives distant vegetation roots and the terrain mesh.
	mask := ramp(86, 515, abs(float32(x))) * ramp(130, 720, h)
	if mask == 0 || a.measured {
		return 0
	}
	amplitude := float64(93 + 173*ramp(1030, 1180, h))
	ridges := render.RidgeField{Seed: 731, Scale: 285, Amplitude: amplitude}
	crags := render.RidgeField{Seed: 249, Scale: 96, Amplitude: 57}
	return mask * (.72*ridges.Height(x, z) + crags.Height(x, z))
}

const (
	ridgeStep   = 8
	ridgeFine   = 640 / ridgeStep
	ridgeWidth  = 2*(ridgeFine+(2000-640)/(2*ridgeStep)) + 1
	ridgeBehind = (standRear + 40) / ridgeStep
	ridgeRows   = ridgeBehind + 2048/ridgeStep + 1
)

// Keep the forest on an 8 m lattice. Beyond the last trees, widen the
// columns to 16 m while sharing edge vertices across the whole mesh.
func ridgeX(i int) int {
	k := i - ridgeWidth/2
	return (k + max(0, k-ridgeFine) + min(0, k+ridgeFine)) * ridgeStep
}

func (a *atlas) mountains(g *grove, start float64) error {
	const width, rows = ridgeWidth, ridgeRows
	var m *geometry
	select {
	case storage := <-a.recycled:
		m, g.stands = storage.mesh, storage.trees
	default:
		m = shape("mountain ridges", mountain)
		m.Vertices = make([]float32, width*rows*12)
		m.Indices = make([]uint32, 0, (width-1)*(rows-1)*6)
	}
	buildIndices := len(m.Indices) == 0
	for j := range rows {
		if err := a.yieldTerrain(); err != nil {
			return err
		}
		z := float64((j - ridgeBehind) * ridgeStep)
		for i := range width {
			x := float64(ridgeX(i))
			h, err := a.height(start+z, x)
			if err != nil {
				return err
			}
			g.seascape = g.seascape || h < 1.5
			lift := a.relief(x, start+z, h)
			k := j*width + i
			v := m.Vertices[12*k : 12*k+12]
			// Keep height invariant across the overlapping tree windows.
			drop := (x*x + max(0, z*z-1024*1024)) / (2 * radius)
			v[0], v[1], v[2] = float32(x), h+lift-float32(drop)-.85, -float32(z)
			v[6], v[7] = mountain, lift
			v[8], v[9], v[10], v[11] = 1, 1, 1, 1
			if buildIndices && i > 0 && j > 0 {
				a, b := uint32(k-width-1), uint32(k)
				m.Indices = append(m.Indices, a, a+1, b, a, b, b-1)
			}
		}
	}
	atHeight := func(x, z int) float32 { return m.Vertices[(z*width+x)*12+1] }
	for j := range rows {
		if err := a.yieldTerrain(); err != nil {
			return err
		}
		for i := range width {
			l, r := atHeight(max(0, i-1), j), atHeight(min(width-1, i+1), j)
			b, f := atHeight(i, max(0, j-1)), atHeight(i, min(rows-1, j+1))
			span := float32(ridgeX(i+1) - ridgeX(i-1))
			n := v3{(l - r) / span, 1, (f - b) / (2 * ridgeStep)}.Normalize()
			v := m.Vertices[(j*width+i)*12:]
			v[3], v[4], v[5] = n[0], n[1], n[2]
			// Concave gullies see less open sky than exposed ridges.
			v[8] = clamp(.84+.041*(4*v[1]-l-r-f-b), .31, 1.12)
		}
	}
	g.horizon = m
	return nil
}

// Interpolate the actual triangle under a tree. Re-evaluating procedural
// relief at the root would let it float above a faceted ridge. The mesh
// diagonal runs from the near left corner to the far right corner.
func (g *grove) ridgeRoot(x, forward float32) (height, normalY, exposure float32) {
	u, w := x/ridgeStep, forward/ridgeStep
	i, j := int(math.Floor(float64(u))), int(math.Floor(float64(w)))
	u -= float32(i)
	w -= float32(j)
	base := ((j+ridgeBehind)*ridgeWidth + i + ridgeWidth/2) * 12
	v := g.horizon.Vertices[base:]
	a, b, c, d := v[1], v[13], v[12*ridgeWidth+1], v[12*ridgeWidth+13]
	dx, dz := b-a, d-b
	if w > u {
		dx, dz = d-c, c-a
	}
	n := v3{-dx, ridgeStep, dz}.Normalize()
	// Reuse the slope facing the sun beyond the shadow cascades.
	sun := n.Dot(sunDirection.Normalize().Mul(-1))
	return a + u*dx + w*dz, n[1], .53 + .75*ramp(-.23, .71, sun)
}
