package main

import (
	"math"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

// Paint one reusable branch in local UV space. Each stroke has a tapered
// outline, a curved midrib and paired lateral veins. The depth and colour
// passes share a cutoff. MSAA colour can resolve partial coverage.
const texels = 512

type spray []byte

func (s spray) stroke(x, y, dx, dy, width, bend, light float32, twig, relief bool) {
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
			if relief {
				// Rotate the folded blade's slopes into the texture axes.
				// A narrow ridge follows the vein, then curls down at the tip.
				across := .37*q + .19*clamp(q*9, -1, 1) + .015*bend
				along := .62*t - .21 + .12*(light-.8)
				if twig {
					across, along = .32*q, 0
				}
				s[k] = byte(clamp(.5+.5*(c*along-sn*across), 0, 1)*255 + .5)
				s[k+1] = byte(clamp(.5+.5*(sn*along+c*across), 0, 1)*255 + .5)
				s[k+2] = byte(min(255, f*250))
				s[k+3] = 255
				continue
			}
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
	pix.stroke(256, 0, 0, 479, 7, 0, .58, true, true)
	for _, side := range []float32{-1, 1} {
		if palm {
			for i := range 38 {
				t := float32(i) / 38
				y := 25 + 426*t + r.between(-3, 3)
				span := r.between(175, 228) * (.32 + .68*sin(.64+2.5*t))
				pix.stroke(256, y, side*span, min(500-y, r.between(44, 97)), r.between(3.6, 7.1), r.between(-10, 10), r.between(.59, 1.16), false, true)
			}
			continue
		}
		for i := range 7 {
			t := float32(i) / 7
			y := 52 + 357*t + r.between(-4, 12)
			span := side * (92 + 63*sin(t*4+.3)) * r.between(.87, 1.1)
			rise := r.between(45, 76)
			pix.stroke(256, y, span, rise, 3, 0, .48, true, true)
			for j := range 9 {
				u := (float32(j) + .5) / 9
				dir := float32(1)
				if j%2 == 0 {
					dir = -1
				}
				pix.stroke(256+span*u, y+rise*u, side*r.between(19, 63), dir*r.between(23, 52), r.between(7, 13), r.between(-9, 9), r.between(.56, 1.26), false, true)
			}
			pix.stroke(256+span*.95, y+rise*.95, side*r.between(41, 61), r.between(13, 48), 14, 6, 1.12, false, true)
		}
	}
	pix.stroke(256, 406, 0, 100, 17, 4, 1.1, false, true)
	tex := leafMips(pix)
	tex.Format = gfx.FormatRGBA8Unorm
	// Neutral slopes beyond cutout edges avoid a false diagonal
	// highlight when bilinear filtering crosses the silhouette.
	for _, level := range tex.Mips {
		for j := 0; j < len(level); j += 4 {
			if level[j+3] == 0 {
				level[j], level[j+1] = 128, 128
			}
		}
	}
	return tex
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

const leafCutoff = .39

func (v *view) maskedLeaves(tex *gfx.TextureData, bend gfx.WindBend, distant bool) gfx.MaterialID {
	return v.leafMaterial(v.uploadMask(tex, distant), bend, distant, nil)
}

func (v *view) uploadMask(tex *gfx.TextureData, distant bool) gfx.TextureID {
	if v.err != nil {
		return 0
	}

	if err := render.PreserveAlphaCoverage(tex, leafCutoff); err != nil {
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
	return id
}

func (v *view) leafMaterial(id gfx.TextureID, bend gfx.WindBend, distant bool, features []string) gfx.MaterialID {
	if v.err != nil {
		return 0
	}
	m, err := v.r.CreateMaterial(&gfx.MaterialDesc{Features: features, Wind: bend, Label: "foliage", NoCastShadows: distant, Shader: program, DoubleSided: true, Alpha: gfx.AlphaMask,
		Textures: gfx.MaterialTextures{BaseColor: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), AlphaCutoff: leafCutoff}})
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
		// Fold each side away from the central twig. The outer leaves
		// hang lower and turn as the branch sweeps towards the light.
		for k := -1; k <= 1; k++ {
			sign := float32(k)
			p := center.Add(side.Mul(sign)).Sub(up.Mul(width * (.22 + .27*t) * sign * sign))
			n := polar(a, .24+t*.52, .84+rise*.64+arch*(.6-t)).Add(polar(a+tau/4, sign*(.38+.24*t), 0)).Normalize()
			tan := side.Sub(n.Mul(n.Dot(side))).Normalize()
			shade := tint[1] * (.39 + t*.88)
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], .5+.5*sign, t, tan[0], tan[1], tan[2], shade)
		}
		if j > 0 {
			for k := range 2 {
				i := start + uint32(3*(j-1)+k)
				g.Indices = append(g.Indices, i, i+1, i+3, i+1, i+4, i+3)
			}
		}
	}
}
