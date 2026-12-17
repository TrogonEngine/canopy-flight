package main

import "github.com/trogonengine/core/contracts/gfx"

// Bake branch shadows and overlapping sprays once. Leaf-sized holes merge
// in the mip chain, leaving the outline of each bough visible at distance.
func standMap(tiered bool) *gfx.TextureData {
	r := rng(997)
	if tiered {
		r = rng(2027)
	}
	pix := make(spray, texels*texels*4)
	pix.stroke(256, 0, -2, 402, 7, 5, .36, true)
	type bough struct{ x, y, w, h float32 }
	var branches []bough
	for i := range 28 {
		t := float32(i) / 27
		a := float32(i) * 2.4
		span := (1 - .78*t*t*t) * r.between(104, 151)
		x, y := span*cos(a), 145+260*t+r.between(-18, 18)
		w, h := r.between(45, 77), r.between(29, 55)
		if tiered {
			// Wider boughs separated by gaps below an umbrella crown.
			x = cos(a) * r.between(89, 136) * (1 - .68*t*t*t*t)
			y = 178 + float32(i/7)*72 + r.between(-15, 15)
			w, h = w*1.16, h*.64
		}
		branches = append(branches, bough{256 + x, y, w, h})
		pix.stroke(256, y*.52, x, y*.48, 3.5, -x*.09, .31, true)
	}
	for _, b := range branches {
		for range 46 {
			a, d := r.between(0, tau), r.between(.08, 1)
			dx, dy := cos(a)*d, sin(a)*d
			x, y := b.x+b.w*dx, b.y+b.h*dy
			glow := (.58 + .29*dy + .13*dx) * (.57 + .57*b.y/460) * r.between(.84, 1.23)
			for range 35 {
				a := r.between(0, tau)
				ex, ey := cos(a)*r.between(0, 22), sin(a)*r.between(0, 14)
				pix.stroke(x+ex, y+ey, cos(a)*13, sin(a)*9-3, r.between(2.3, 4.7), 1, glow*r.between(.68, 1.38), false)
			}
		}
	}
	tex := leafMips(pix)
	tex.Label = "hillside broadleaf"
	return tex
}

// Three intersecting crowns and a tilted upper layer keep the canopy
// filled from above. Separate normals round the lighting across each tree.
func standMesh() *geometry {
	g := shape("hillside broadleaf", canopy)
	for i := range 4 {
		a := float32(i) * tau / 6
		j := uint32(len(g.Vertices) / 12)
		for _, uv := range [4][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			u, v := uv[0], uv[1]
			p := polar(a, (u-.5)*1.08, v*(1.17-.073*float32(i)+.19*(u-.5))-.03)
			if i == 3 {
				p = v3{u - .5, .46 + .48*v + .12*(u-.5), 1.12 * (v - .57)}
			}
			n := v3{p[0] * 1.6, .35 + p[1], p[2] * 1.6}.Normalize()
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], u, v, 1, 1, 1, canopy)
		}
		g.Indices = append(g.Indices, j, j+1, j+2, j+1, j+3, j+2, j+2, j+1, j, j+2, j+3, j+1)
	}
	return g
}
