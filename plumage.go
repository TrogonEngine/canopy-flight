package main

// Each ring runs from the back down both flanks to the keel. Independent
// upper and lower radii give the breast more volume than the shoulders.
type contour struct{ z, y, width, back, belly float32 }

func (c contour) point(a float32) v3 {
	h := c.back
	if cos(a) < 0 {
		h = c.belly
	}
	return v3{c.width * sin(a), c.y + h*cos(a), c.z}
}

func torso(g *geometry, hero bool) {
	sections := []contour{
		{-.396, .06, .024, .027, .032},
		{-.339, .056, .105, .10, .147},
		{-.265, .047, .148, .136, .205},
		{-.17, .038, .17, .161, .238},
		{-.06, .028, .176, .158, .234},
		{.056, .015, .165, .145, .202},
		{.167, .003, .14, .128, .155},
		{.283, -.012, .102, .099, .095},
		{.365, -.025, .07, .069, .05},
		{.429, -.041, .016, .021, .012},
	}
	if !hero {
		contourMesh(g, sections, 14, flockBreast, white)
		return
	}
	keys := []contour{
		{-.476, .061, .015, .014, .017},
		{-.425, .043, .102, .109, .108},
		{-.357, .037, .15, .153, .172},
		{-.245, .029, .185, .184, .218},
		{-.125, .016, .193, .178, .225},
		{.016, .007, .179, .154, .197},
		{.148, -.002, .151, .127, .157},
		{.287, -.008, .114, .092, .099},
		{.394, -.019, .084, .064, .058},
		{.468, -.025, .015, .017, .016},
	}
	rings := smoothContour(keys, 3)
	contourMesh(g, rings, 44, breast, rgb(0x165944))
	down(g, rings, false)
}

func contourMesh(g *geometry, sections []contour, sides int, part float32, color v3) {
	for j, c := range sections {
		for i := range sides {
			a := float32(i) * tau / float32(sides)
			p := c.point(a)
			dz := sections[min(j+1, len(sections)-1)].point(a).Sub(sections[max(j-1, 0)].point(a))
			n := dz.Cross(c.point(a + .01).Sub(c.point(a - .01))).Normalize()
			col := color
			if part == flockBreast {
				col = white.Mul(.63 + .18*cos(a))
			}
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], part, cos(a), col[0], col[1], col[2], c.z)
			if j > 0 {
				b := uint32((j-1)*sides + i)
				d := uint32((j-1)*sides + (i+1)%sides)
				g.Indices = append(g.Indices, b, b+uint32(sides), d, d, b+uint32(sides), d+uint32(sides))
			}
		}
	}
	// The front sits inside the bill or neck. Close the last ring at the joint.
	for i := range sides {
		end := sections[len(sections)-1]
		g.triangle(v3{0, end.y, end.z + .01}, end.point(float32(i+1)*tau/float32(sides)), end.point(float32(i)*tau/float32(sides)), rgb(0x193034), false)
	}
}

// The nearest companions use distinct flight silhouettes. All of a
// variant's birds share the same five meshes, including mirrored wings.
func companionFeathers(wing, tips, tail *geometry, variant int) {
	span, fan, fork := float32(1), float32(.76), float32(0)
	switch variant {
	case 1:
		span, fan, fork = 1.12, .61, .37
	case 2:
		span, fan = .89, .95
	}
	for i := -3; i <= 3; i++ {
		x := float32(i) / 3
		b := v3{x * .138, -.065 - .047*x*x, fan - .13*x*x + fork*x*x*x*x}
		part := float32(flightVane)
		if abs(x) > .8 {
			part = outerTail
		}
		vane(tail, v3{x * .041, .032 - .015*x*x, 0}, b, .055, rgb(0x526580), up, part)
	}
	for i := range 8 {
		u := float32(i) / 7
		a := v3{.53 * u, .041 + .034*sin(3*u), -.14 + .055*u}
		b := v3{.048 + .57*u, -.039 + .023*u, .345 - .118*u + .053*sin(3*u)}
		vane(wing, a, b, .08, rgb(0x414760), up, barredVane)
		vane(wing, a.Add(up.Mul(.024)), a.Add(b.Sub(a).Mul(.64)).Add(up.Mul(.029)), .064, white.Mul(.82-.33*u), up, covert)
		tip := v3{span * (.545 + .14*sin(4.3*u) - .268*u*u), -.042 - .066*u, .008 + .365*u}
		root := v3{-.053, .018, -.114 + .19*u}
		vane(tips, root, tip, .056+.022*u, rgb(0x3c4865), up, flightVane)
		if variant != 0 {
			vane(tips, root.Add(up.Mul(.026)), root.Add(tip.Sub(root).Mul(.56)).Add(up.Mul(.042)), .052, white.Mul(.68), up, covert)
		}
	}
}
