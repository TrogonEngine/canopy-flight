package main

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
	"math"
	"math/rand/v2"
)

type v3 = mgl32.Vec3
type v4 = mgl32.Vec4
type matrix = mgl32.Mat4

const tau = 2 * math.Pi

var up = v3{0, 1, 0}

func sin(x float32) float32         { return float32(math.Sin(float64(x))) }
func cos(x float32) float32         { return float32(math.Cos(float64(x))) }
func abs(x float32) float32         { return float32(math.Abs(float64(x))) }
func clamp(x, a, b float32) float32 { return min(b, max(a, x)) }
func mix(a, b, t float32) float32   { return a + (b-a)*t }
func at(p v3) matrix                { return mgl32.Translate3D(p[0], p[1], p[2]) }
func scale(x, y, z float32) matrix  { return mgl32.Scale3D(x, y, z) }
func uniform(s float32) matrix      { return scale(s, s, s) }
func yaw(a float32) matrix          { return mgl32.HomogRotate3DY(a) }
func roll(a float32) matrix         { return mgl32.HomogRotate3DZ(a) }
func pitch(a float32) matrix        { return mgl32.HomogRotate3DX(a) }
func polar(angle, r, y float32) v3  { return v3{cos(angle) * r, y, sin(angle) * r} }
func rgb(c uint32) v3 {
	v := v3{float32(c >> 16 & 255), float32(c >> 8 & 255), float32(c & 255)}
	for i := range v {
		v[i] = float32(math.Pow(float64(v[i])/255, 2.2))
	}
	return v
}

var white = v3{1, 1, 1}

type random struct{ *rand.Rand }

func rng(seed uint64) random                  { return random{rand.New(rand.NewPCG(seed, 0x229845))} }
func (r random) between(a, b float32) float32 { return mix(a, b, r.Float32()) }
func (r random) choose(colors ...uint32) v3   { return rgb(colors[r.IntN(len(colors))]) }

const (
	leaf = iota
	animal
	canopy
	_ // Reserved material kind.
	rock
	pollen
	mountain
)

// The material uses the spare tangent channels for a per-vertex linear tint.
type geometry struct {
	gfx.MeshData
	kind float32
}

func shape(label string, kind float32) *geometry {
	return &geometry{MeshData: gfx.MeshData{Label: label, Format: gfx.MeshPosNormalUVTangent}, kind: kind}
}
func (g *geometry) triangle(a, b, c, tint v3, double bool) {
	n := b.Sub(a).Cross(c.Sub(a))
	if n.LenSqr() < 1e-15 {
		return
	}
	n = n.Normalize()
	j := uint32(len(g.Vertices) / 12)
	for _, v := range [3]v3{a, b, c} {
		g.Vertices = append(g.Vertices, v[0], v[1], v[2], n[0], n[1], n[2], g.kind, 0, tint[0], tint[1], tint[2], 1)
	}
	g.Indices = append(g.Indices, j, j+1, j+2)
	if double {
		g.Indices = append(g.Indices, j+2, j+1, j)
	}
}
func (g *geometry) quad(a, b, c, d, tint v3, double bool) {
	g.triangle(a, b, c, tint, double)
	g.triangle(a, c, d, tint, double)
}

// Share rings and transform the ellipsoid gradient for smooth normals.
func (g *geometry) ovoid(center, size v3, rot matrix, color v3, n int) {
	base := uint32(len(g.Vertices) / 12)
	for j := 0; j <= n/2; j++ {
		b := float32(j)*tau/float32(n) - tau/4
		for i := range n {
			a := float32(i) * tau / float32(n)
			x, y, z := cos(b)*cos(a), sin(b), cos(b)*sin(a)
			p := rot.Mul4x1(v4{x * size[0], y * size[1], z * size[2], 0}).Vec3().Add(center)
			normal := rot.Mul4x1(v4{x / size[0], y / size[1], z / size[2], 0}).Vec3().Normalize()
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], normal[0], normal[1], normal[2], g.kind, 0, color[0], color[1], color[2], 1)
			if j == 0 {
				continue
			}
			left, right := base+uint32((j-1)*n+i), base+uint32((j-1)*n+(i+1)%n)
			row := uint32(n)
			if j < n/2 {
				g.Indices = append(g.Indices, left, left+row, right+row)
			}
			if j > 1 {
				g.Indices = append(g.Indices, left, right+row, right)
			}
		}
	}
}
func (g *geometry) oval(center, size v3, c uint32, n int) {
	g.ovoid(center, size, mgl32.Ident4(), rgb(c), n)
}
func (g *geometry) stem(a, b v3, base, tip float32, c v3, n int) {
	axis := b.Sub(a).Normalize()
	f := v3{1, 0, 0}
	if abs(axis[0]) > .95 {
		f = up
	}
	u := axis.Cross(f).Normalize()
	v := axis.Cross(u)
	dir := func(i int) v3 { t := float32(i) * tau / float32(n); return u.Mul(cos(t)).Add(v.Mul(sin(t))) }
	for i := range n {
		x, y := dir(i), dir(i+1)
		g.quad(a.Add(x.Mul(base)), a.Add(y.Mul(base)), b.Add(y.Mul(tip)), b.Add(x.Mul(tip)), c, false)
	}
}

// A folded, pointed blade from a root via a raised vein to a tip.
func (g *geometry) blade(a, mid, b, width v3, c v3) {
	left, right := mid.Sub(width), mid.Add(width)
	ridge := mid.Add(up.Mul(width.Len() * .27))
	g.triangle(a, left, ridge, c, true)
	g.triangle(left, b, ridge, c, true)
	g.triangle(a, ridge, right, c.Mul(.8), true)
	g.triangle(right, ridge, b, c.Mul(.8), true)
}
