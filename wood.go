package main

// A sequence of cross sections forms a limb. The seam repeats the first
// vertex so the bark coordinates stay continuous around each section.
type ring struct {
	center v3
	radius float32
}

func (g *geometry) limb(sides int, color v3, path ...ring) {
	// Round the bends of nearby limbs with a corner-cutting subdivision.
	if sides >= 6 {
		rounded := []ring{path[0]}
		for i := 1; i < len(path)-1; i++ {
			for _, j := range []int{i - 1, i + 1} {
				rounded = append(rounded, ring{path[i].center.Mul(.77).Add(path[j].center.Mul(.23)), mix(path[i].radius, path[j].radius, .23)})
			}
		}
		path = append(rounded, path[len(path)-1])
	}
	axis := path[len(path)-1].center.Sub(path[0].center).Normalize()
	ref := v3{1, 0, 0}
	if abs(axis[0]) > .85 {
		ref = up
	}
	u := axis.Cross(ref).Normalize()
	v := axis.Cross(u)
	start := uint32(len(g.Vertices) / 12)
	var length float32
	for j, section := range path {
		if j > 0 {
			length += section.center.Sub(path[j-1].center).Len()
		}
		below, above := path[max(0, j-1)], path[min(len(path)-1, j+1)]
		tangent := above.center.Sub(below.center).Normalize()
		for k := 0; k <= sides; k++ {
			t := float32(k) / float32(sides)
			a := tau * t
			dir := u.Mul(cos(a)).Add(v.Mul(sin(a)))
			p := section.center.Add(dir.Mul(section.radius * (1 + .069*sin(a*4+length*7) + .04*sin(a*3))))
			n := dir.Sub(tangent.Mul(tangent.Dot(dir))).Normalize()
			c := color.Mul(.86 + .14*sin(a*3+length*4))
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], -1-t, length, c[0], c[1], c[2], 1)
			if j == 0 || k == sides {
				continue
			}
			b := start + uint32(j*(sides+1)+k)
			a0 := b - uint32(sides+1)
			g.Indices = append(g.Indices, a0, a0+1, b, b, a0+1, b+1)
		}
	}
}

func trunk(r random, palm bool) *geometry {
	g := shape("rainforest timber", leaf)
	b := r.between(-.066, .066)
	wood := rgb(0x674e39)
	if !palm {
		g.limb(5, wood, ring{v3{0, -.10, 0}, .048}, ring{v3{b, .53, 0}, .022}, ring{v3{0, .96, 0}, .008})
		return g
	}
	// A flared foot, gently bowed stem and swollen crownshaft.
	g.limb(11, rgb(0x95775c), ring{v3{0, -.08, 0}, .034},
		ring{v3{0, .02, 0}, .024}, ring{v3{b * .55, .21, .012}, .015},
		ring{v3{b, .51, .024}, .012}, ring{v3{b * .63, .76, .018}, .011},
		ring{v3{b * .19, .90, .005}, .014}, ring{v3{0, .966, 0}, .022})
	for i := 0; i < len(g.Vertices); i += 12 {
		g.Vertices[i+6] -= 2 // palm bark, continuous around the seam
	}
	return g
}
