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

func trunk(r random, palm, detail bool) *geometry {
	g := shape("rainforest timber", leaf)
	b := r.between(-.066, .066)
	wood := rgb(0x674e39)
	if !detail {
		g.limb(5, wood, ring{v3{0, -.10, 0}, .048}, ring{v3{b, .53, 0}, .022}, ring{v3{0, .96, 0}, .008})
		return g
	}
	if palm {
		g.limb(11, rgb(0x756348), ring{v3{0, -.08, 0}, .035}, ring{v3{b * .54, .22, 0}, .019}, ring{v3{b, .49, 0}, .016}, ring{v3{b * .7, .79, 0}, .014}, ring{v3{0, .97, 0}, .021})
		return g
	}
	fork := v3{b, .55, 0}
	g.limb(14, wood, ring{v3{0, -.13, 0}, .074}, ring{v3{0, .05, 0}, .046}, ring{v3{b * .38, .24, .013}, .029}, ring{fork, .021}, ring{v3{b * .45, .78, -.015}, .014}, ring{v3{0, .97, 0}, .006})
	for i := range 5 {
		a := float32(i) * 2.39996
		g.limb(6, rgb(0x5b5436), ring{v3{b * .35, .21, .012}, .018}, ring{polar(a, .058, .04), .023}, ring{polar(a, .16, -.04), .009})
		joint := fork.Add(polar(a, .079, r.between(.08, .22)))
		knee := polar(a+.17, .129, .84)
		g.limb(6, wood, ring{fork, .015}, ring{joint, .012}, ring{knee, .006}, ring{polar(a+.12, .153, .955), .002})
		g.limb(4, wood, ring{joint, .006}, ring{polar(a-.49, .132, .81), .004}, ring{polar(a-.61, .18, .9), .001})
	}
	return g
}
