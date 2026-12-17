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
	sides := 14
	if hero {
		sides = 36
	}
	for j, c := range sections {
		for i := range sides {
			a := float32(i) * tau / float32(sides)
			p := c.point(a)
			dz := sections[min(j+1, len(sections)-1)].point(a).Sub(sections[max(j-1, 0)].point(a))
			n := dz.Cross(c.point(a + .01).Sub(c.point(a - .01))).Normalize()
			col := white.Mul(.63 + .18*cos(a))
			part := float32(flockBreast)
			if hero {
				part = breast
				col = rgb(0x075747)
			}
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], part, cos(a), col[0], col[1], col[2], c.z)
			if j > 0 {
				b := uint32((j-1)*sides + i)
				d := uint32((j-1)*sides + (i+1)%sides)
				g.Indices = append(g.Indices, b, b+uint32(sides), d, d, b+uint32(sides), d+uint32(sides))
			}
		}
	}
	if hero {
		// Anchor the scarlet flank rows directly on consecutive breast rings.
		r := rng(149)
		for j := 4; j < 8; j++ {
			for i := -7; i <= 7; i++ {
				a := float32(tau/2) + (float32(i)+.45*float32(j%2))*.18
				b := a + r.between(-.046, .046)
				normal := v3{sin(a), cos(a), 0}
				shift := r.between(.06, .53)
				root := sections[j-1].point(a).Mul(shift).Add(sections[j].point(a).Mul(1 - shift))
				tip := sections[j].point(b).Mul(shift).Add(sections[j+1].point(b).Mul(1 - shift)).Add(normal.Mul(r.between(.002, .007)))
				vane(g, root, tip, .019, r.choose(0xc82617, 0xd12e1b, 0xb81e15, 0xc2281c), normal, flank)
			}
		}
	}
	// The front opening sits inside the neck. Close the rump over the tail pivot.
	for i := range sides {
		end := sections[len(sections)-1]
		g.triangle(v3{0, end.y, end.z + .01}, end.point(float32(i+1)*tau/float32(sides)), end.point(float32(i)*tau/float32(sides)), rgb(0x193034), false)
	}
}

// Overlap short plumes down the back of the skull into the collar. They
// turn with the head and cover the seam even at the limit of the yaw.
func nape(g *geometry) {
	r := rng(816)
	for j := range 5 {
		for i := -6; i <= 6; i++ {
			a := (float32(i) + .47*float32(j%2)) * .211
			t := float32(j)*.28 + .44
			point := func(b float32) v3 {
				return v3{.17 * sin(a) * sin(b), .017 + .175*cos(b), .18 * cos(a) * sin(b)}
			}
			n := v3{sin(a) * sin(t+.3), cos(t + .3), cos(a) * sin(t+.3)}
			end := point(t + r.between(.51, .64)).Add(n.Mul(.009))
			end[2] += .018 * float32(j)
			color := r.choose(0x07654c, 0x09795a, 0x147957, 0x0c6951, 0x0b604f)
			vane(g, point(t), end, .022, color, n, covert)
		}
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
