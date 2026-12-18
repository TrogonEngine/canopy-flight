package main

// Interpolate the outline before building the rings. The tangent follows
// the slope between neighbouring stations even at uneven spacing.
func smoothContour(keys []contour, steps int) []contour {
	out := make([]contour, 0, (len(keys)-1)*steps+1)
	for i := 0; i < len(keys)-1; i++ {
		a, b := keys[i], keys[i+1]
		prev, next := keys[max(i-1, 0)], keys[min(len(keys)-1, i+2)]
		for j := range steps {
			t := float32(j) / float32(steps)
			lerp := func(p, x, y, n float32) float32 {
				m0 := (y - p) * (b.z - a.z) / (b.z - prev.z)
				m1 := (n - x) * (b.z - a.z) / (next.z - a.z)
				return mix(x, y, t*t*(3-2*t)) + t*(1-t)*((1-t)*m0-t*m1)
			}
			out = append(out, contour{mix(a.z, b.z, t), lerp(prev.y, a.y, b.y, next.y),
				lerp(prev.width, a.width, b.width, next.width), lerp(prev.back, a.back, b.back, next.back), lerp(prev.belly, a.belly, b.belly, next.belly)})
		}
	}
	return append(out, keys[len(keys)-1])
}

func trogonHead(head *geometry) {
	// A single sweep joins the forehead, cheeks and nape. The last rings
	// slide inside the mantle when the head turns.
	c := smoothContour([]contour{
		{-.214, -.016, .009, .017, .007},
		{-.199, -.006, .067, .061, .060},
		{-.164, .003, .114, .114, .109},
		{-.114, .011, .15, .151, .137},
		{-.051, .018, .172, .17, .161},
		{.022, .016, .179, .173, .178},
		{.088, .004, .171, .16, .163},
		{.15, -.017, .144, .131, .142},
		{.205, -.039, .099, .095, .104},
		{.248, -.061, .033, .035, .041},
		{.252, -.065, .002, .003, .003},
	}, 3)
	contourMesh(head, c, 48, hood, rgb(0x126a59))
	down(head, c, true)
	beak(head)
	for _, side := range []float32{-1, 1} {
		// Tilt the orbital ring into the cheek. Its outer edge sits flush
		// with the face and the cornea projects beyond the dark iris.
		rot := yaw(.36 * side)
		socket := v3{side * .159, .015, -.087}
		lens := func(part, offset, depth, h, w float32, col uint32) {
			head.kind = part
			p := socket.Add(rot.Mul4x1(v4{side * offset, 0, 0, 0}).Vec3())
			head.ovoid(p, v3{depth, h, w}, rot, rgb(col), 24)
		}
		lens(eye, -.004, .015, .055, .057, 0x09131c)
		lens(bill, 0, .014, .047, .049, 0xd6ac53)
		lens(eye, .004, .014, .042, .044, 0x452913)
		lens(eye, .009, .013, .037, .039, 0x06070b)
		head.kind = glint
		head.oval(socket.Add(rot.Mul4x1(v4{side * .021, .014, -.012, 0}).Vec3()), v3{.003, .006, .006}, 0xfffbed, 10)
		head.kind = eye
		head.oval(v3{side * .046, .001, -.23}, v3{.004, .004, .009}, 0x422c1a, 10)
	}
}

// Small, overlapping plumes track the curved surface rather than bridging
// the neck. Their tips lift a few millimetres above the skin. The colours
// and normals blend into the skin at the root.
func down(g *geometry, rings []contour, head bool) {
	r := rng(506)
	start, end, spacing := 9, len(rings)-6, 2
	if head {
		start, end = 7, len(rings)-7
	}
	for row := start; row < end; row += spacing {
		for i := -7; i <= 7; i++ {
			a := (float32(i) + r.between(-.18, .18) + .43*float32((row/spacing)%2)) * .171
			root := row + r.IntN(2)
			if head && rings[root].z < -.07 && abs(a) > .94 {
				continue
			}
			width := r.between(.09, .129)
			turn := .064*sin(a) + r.between(-.051, .051)
			col := r.choose(0x255239, 0x154d38, 0x175748, 0x246049, 0x2c593e)
			if head {
				col = col.Add(v3{.013, .014, 0})
			}
			for j, w := range [...]float32{.27, .87, 1, .9, .26} {
				u := float32(j) / 4
				idx := root + j
				c := rings[idx]
				for k := -1; k <= 1; k++ {
					x := float32(k)
					angle := a + turn*u + x*w*width
					dz := rings[min(idx+1, len(rings)-1)].point(angle).Sub(rings[idx-1].point(angle))
					tangent := c.point(angle + .01).Sub(c.point(angle - .01)).Normalize()
					n := dz.Cross(tangent).Normalize()
					p := c.point(angle).Add(n.Mul(-.0015 + .007*u - .002*x*x*w))
					n = n.Add(tangent.Mul(.16 * x)).Sub(dz.Normalize().Mul(.047)).Normalize()
					v := uint32(len(g.Vertices) / 12)
					g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], downFeather, x, col[0], col[1], col[2], u)
					if j > 0 && k > -1 {
						g.Indices = append(g.Indices, v-4, v-1, v, v-4, v, v-3)
					}
				}
			}
		}
	}
}

func trogonTail(tail *geometry) {
	// Taper the dark inner layer between the two fans. The outermost
	// feathers and the last few centimetres of each tip remain separate.
	contourMesh(tail, []contour{
		{0, .002, .046, .016, .018},
		{.24, -.008, .062, .024, .024},
		{.51, -.028, .081, .019, .021},
		{.706, -.046, .094, .012, .017},
		{.817, -.052, .03, .004, .006},
	}, 18, animal, rgb(0x193332))
	// Layer the central pair above graduated outer feathers. The fan has
	// enough camber to show its thickness during the side-on glide.
	for i := -5; i <= 5; i++ {
		f := float32(i) / 5
		edge := abs(f)
		a := v3{.054 * f, .021 - .028*edge, -.024}
		b := v3{.136 * f, -.051 - .051*edge*edge, .91 - .142*edge*edge}
		colour, part := rgb(0x21473e), float32(flightVane)
		if edge > .55 {
			colour, part = rgb(0x202528), outerTail
		}
		vane(tail, a, b, .041, colour.Mul(1-.36*edge), up, part)
		if edge <= .8 {
			// A second fan closes the underside of the tail in profile.
			vane(tail, a.Sub(up.Mul(.041)), b.Sub(up.Mul(.014)), .043, rgb(0x292a2c), up.Mul(-1), outerTail)
		}
	}
	for i := -5; i <= 5; i++ {
		x := float32(i) * .017
		for row := range 2 {
			h := float32(row)
			a := v3{x, .078 + .016*h - 5*x*x, -.109 - .037*h}
			b := v3{x * .86, .019 + .019*h - 3*x*x, .324 - abs(x)*1.36 - .093*h + .012*sin(74*x)}
			vane(tail, a, b, .019, rgb(0x165140).Mul(.76+.2*h+.1*cos(86*x)), up, downFeather)
		}
	}
}

func trogonWing(wing, tips *geometry) {
	r := rng(389)
	// Sweep the secondaries towards the wrist. A continuous line of
	// overlapping coverts softens the bend between arm and hand.
	for i := range 13 {
		f := float32(i) / 12
		a := v3{.04 + .49*f, .014 + .029*sin(3*f), -.118 + .055*f}
		b := v3{.057 + .627*f, -.071 + .051*f, .38 - .143*f + .092*sin(3.5*f) + r.between(-.009, .009)}
		vane(wing, a, b, .062, rgb(0x302f32).Mul(r.between(.75, 1.18)), up, flightVane)
		length := b.Sub(a)
		vane(wing, a.Sub(up.Mul(.021)), a.Add(length.Mul(.75-.28*f)).Sub(up.Mul(.035)), .053, rgb(0x696864), up.Mul(-1), barredVane)
		vane(wing, a.Add(up.Mul(.012)), a.Add(length.Mul(.83-.155*f+r.between(-.03, .03))).Add(up.Mul(.035)), .049, rgb(0x383838), up, barredVane)
	}
	for j := range 4 {
		for i := range 14 {
			f := (float32(i) + .48*float32(j%2)) / 14
			h := float32(j)
			a := v3{.543 * f, .042 + .043*sin(3*f) + h*.008, -.186 + .067*f - .018*sin(3*f)}
			tip := a.Add(v3{.079 + .114*f, -.061 + .016*h, .337 - .074*h - .095*f + .023*sin(5*f) + r.between(-.018, .018)})
			col := []uint32{0x3c3e3a, 0x29453d, 0x23533d, 0x235c42}[j]
			kind := float32(covert)
			if j == 0 || j == 1 && f > .37 {
				kind = barredVane
			}
			vane(wing, a, tip, .039, rgb(col).Mul(r.between(.77, 1.18)), up, kind)
		}
	}
	// The leading primary is shorter. The longest tips fan out behind it.
	ends := [...]v3{
		{.462, .024, -.08}, {.582, .017, -.015}, {.657, .004, .058}, {.677, -.012, .141},
		{.645, -.029, .211}, {.581, -.046, .274}, {.50, -.058, .303}, {.41, -.065, .343},
		{.311, -.072, .361}, {.212, -.069, .356}, {.125, -.061, .329},
	}
	for i, b := range ends {
		f := float32(i) / float32(len(ends)-1)
		a := v3{-.085, .047 - .059*f, -.128 + .228*f}
		vane(tips, a, b, .048+.023*f, rgb(0x28282a).Mul(r.between(.75, 1.15)), up, flightVane)
		d := b.Sub(a)
		vane(tips, a.Add(up.Mul(.018)), a.Add(d.Mul(.64-.21*f+.032*sin(23*f))).Add(up.Mul(.036)), .05, rgb(0x3b3e3d), up, covert)
		vane(tips, a.Add(up.Mul(.037)), a.Add(d.Mul(.34-.115*f+.045*sin(19*f))).Add(up.Mul(.057)), .043, rgb(0x245046).Mul(.88+.13*cos(27*f)), up, covert)
	}
}
