package main

import (
	"math"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/render"
)

// Paint one reusable branch in local UV space. Each stroke has a tapered
// outline, a curved midrib and paired lateral veins. The same alpha test
// runs in both the depth prepass and the colour pass.
const texels = 512

type spray []byte

func (s spray) stroke(x, y, dx, dy, width, bend, light float32, twig bool) {
	length := float32(math.Hypot(float64(dx), float64(dy)))
	c, sn := dx/length, dy/length
	margin := width + abs(bend) + 1
	x0, x1 := max(0, int(min(x, x+dx)-margin)), min(texels, int(max(x, x+dx)+margin))
	y0, y1 := max(0, int(min(y, y+dy)-margin)), min(texels, int(max(y, y+dy)+margin))
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			u, v := float32(i)-x, float32(j)-y
			t := (u*c + v*sn) / length
			if t < 0 || t > 1 {
				continue
			}
			arch := 4 * t * (1 - t)
			w := width * (1 - .52*t)
			if !twig {
				w = width * arch * (.83 + .33*t)
			}
			q := (v*c - u*sn - bend*arch) / max(.01, w)
			if abs(q) > 1 {
				continue
			}
			f := light
			if !twig {
				f *= .66 + .27*t + .15*(1-abs(q)) + .1*q
				if abs(q)*w < .8 || abs(sin(26*(t-.17*abs(q)))) < .12 {
					f += .112
				}
			}
			k := (j*texels + i) * 4
			s[k] = byte(min(255, f*246))
			s[k+1] = byte(min(255, f*250))
			s[k+2] = byte(min(255, f*mix(252, 194, t)))
			s[k+3] = 255
		}
	}
}
func foliageMap(palm bool) *gfx.TextureData {
	r := rng(319)
	pix := make(spray, texels*texels*4)
	pix.stroke(256, 0, 0, 479, 7, 0, .58, true)
	for _, side := range []float32{-1, 1} {
		if palm {
			for i := range 38 {
				t := float32(i) / 38
				y := 25 + 426*t + r.between(-3, 3)
				span := r.between(175, 228) * (.32 + .68*sin(.64+2.5*t))
				pix.stroke(256, y, side*span, min(500-y, r.between(44, 97)), r.between(3.6, 7.1), r.between(-10, 10), r.between(.59, 1.16), false)
			}
			continue
		}
		for i := range 7 {
			t := float32(i) / 7
			y := 7 + 358*t + r.between(-5, 9)
			span := side * (110 + 48*sin(t*4+.3)) * r.between(.87, 1.1)
			rise := r.between(46, 82)
			pix.stroke(256, y, span, rise, 3, 0, .48, true)
			for j := range 9 {
				u := (float32(j) + .5) / 9
				dir := float32(1)
				if j%2 == 0 {
					dir = -1
				}
				pix.stroke(256+span*u, y+rise*u, side*r.between(19, 63), dir*r.between(27, 61), r.between(9, 16), r.between(-9, 9), r.between(.56, 1.26), false)
			}
			pix.stroke(256+span*.95, y+rise*.95, side*r.between(47, 68), r.between(13, 50), 18, 6, 1.12, false)
		}
	}
	pix.stroke(256, 406, 0, 100, 17, 4, 1.1, false)
	return leafMips(pix)
}

// Average colours only over covered pixels to prevent black fringes.
// Preserve fractional coverage for the texture sampler at distance.
func leafMips(pix spray) *gfx.TextureData {
	return treeMips("leaf spray", texels, pix)
}

func treeMips(label string, width int, pix spray) *gfx.TextureData {
	t := &gfx.TextureData{Label: label, Width: uint32(width), Height: uint32(width), Format: gfx.FormatRGBA8UnormSRGB, Mips: [][]byte{pix}}
	for size := width; size > 1; size /= 2 {
		next := make(spray, size*size)
		for y := 0; y < size; y += 2 {
			for x := 0; x < size; x += 2 {
				idx := (y*size + x) * 4
				k := y/2*size*2 + x*2
				var sum [4]int
				for _, i := range [4]int{idx, idx + 4, idx + 4*size, idx + 4*size + 4} {
					a := int(pix[i+3])
					sum[3] += a
					for j := range 3 {
						sum[j] += a * int(pix[i+j])
					}
				}
				for j := range 3 {
					next[k+j] = byte(sum[j] / max(1, sum[3]))
				}
				next[k+3] = byte((sum[3] + 2) / 4)
			}
		}
		t.Mips = append(t.Mips, next)
		pix = next
	}
	return t
}

func (v *view) foliageMaterial(palm, grounded bool) gfx.MaterialID {
	bend := gfx.WindBend{Sway: .5, Flutter: .53}
	if grounded {
		bend = gfx.WindBend{Flutter: .28}
	}
	return v.maskedLeaves(foliageMap(palm), bend, false)
}

func (v *view) maskedLeaves(tex *gfx.TextureData, bend gfx.WindBend, distant bool) gfx.MaterialID {
	if v.err != nil {
		return 0
	}
	const cutoff = .39

	if err := render.PreserveAlphaCoverage(tex, cutoff); err != nil {
		v.err = err
		return 0
	}
	if distant {
		// A grazing sheet can select the 1x1 mip even when it spans many
		// pixels lengthwise. Its average alpha would draw a solid line.
		tex.Mips[len(tex.Mips)-1][3] = 0
	}
	id, err := v.r.UploadTexture(tex)
	if err != nil {
		v.err = err
		return 0
	}
	m, err := v.r.CreateMaterial(&gfx.MaterialDesc{Wind: bend, Label: tex.Label, NoCastShadows: distant, Shader: program, Alpha: gfx.AlphaMask,
		Textures: gfx.MaterialTextures{BaseColor: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), AlphaCutoff: cutoff}})
	v.err = err
	return m
}

// Each spray curves out of the crown. Share vertices along the spine and
// interpolate normals across the whole canopy instead of lighting flat faces.
func (g *geometry) frond(base v3, a, length, rise, arch, width, twist float32, tint v3, segments int) {
	start := uint32(len(g.Vertices) / 12)
	for j := 0; j <= segments; j++ {
		t := float32(j) / float32(segments)
		center := base.Add(polar(a, length*t, rise*t+4*t*(1-t)*arch))
		side := polar(a+tau/4, width, twist*t)
		for k := range 2 {
			sign := float32(2*k - 1)
			p := center.Add(side.Mul(sign))
			n := polar(a, .24+t*.52, .84+rise*.64+arch*(.6-t)).Add(side.Mul(sign * .55)).Normalize()
			c := tint.Mul(.37 + t*.91)
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], float32(k), t, c[0], c[1], c[2], 1)
		}
		if j == 0 {
			continue
		}
		i := start + uint32(2*(j-1))
		g.Indices = append(g.Indices, i, i+1, i+2, i+1, i+3, i+2, i+2, i+1, i, i+2, i+3, i+1)
	}
}
