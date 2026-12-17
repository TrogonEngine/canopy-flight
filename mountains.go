package main

import "github.com/trogonengine/render"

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

// Sample on a fixed 16 m lattice. A 256 m window shift only changes the
// rows at the ends. Adjacent triangles share positions and normals.
func (a *atlas) mountains(g *grove, start float64) error {
	const width, rows = 251, 129
	m := shape("mountain ridges", mountain)
	m.Vertices = make([]float32, width*rows*12)
	m.Indices = make([]uint32, 0, (width-1)*(rows-1)*6)
	for j := range rows {
		z := float64(j * 16)
		for i := range width {
			x := float64((i - width/2) * 16)
			h, err := a.height(start+z, x)
			if err != nil {
				return err
			}
			g.seascape = g.seascape || h < 1.5
			lift := a.relief(x, start+z, h)
			k := j*width + i
			v := m.Vertices[12*k : 12*k+12]
			v[0], v[1], v[2] = float32(x), h+lift-float32((x*x+z*z)/(2*radius))-.85, -float32(z)
			v[6], v[7] = mountain, lift
			v[8], v[9], v[10], v[11] = 1, 1, 1, 1
			if i > 0 && j > 0 {
				a, b := uint32(k-width-1), uint32(k)
				m.Indices = append(m.Indices, a, a+1, b, a, b, b-1)
			}
		}
	}
	atHeight := func(x, z int) float32 { return m.Vertices[(z*width+x)*12+1] }
	for j := range rows {
		for i := range width {
			l, r := atHeight(max(0, i-1), j), atHeight(min(width-1, i+1), j)
			b, f := atHeight(i, max(0, j-1)), atHeight(i, min(rows-1, j+1))
			n := v3{l - r, 32, f - b}.Normalize()
			v := m.Vertices[(j*width+i)*12:]
			v[3], v[4], v[5] = n[0], n[1], n[2]
			// Concave gullies see less open sky than exposed ridges.
			v[8] = clamp(.84+.021*(4*v[1]-l-r-f-b), .31, 1.12)
		}
	}
	g.horizon = m
	return nil
}
