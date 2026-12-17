package main

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

type bird struct{ body, head, tail, arm, hand gfx.MeshID }

// Surface IDs correspond to the material branches in bird.wgsl.
const (
	flightVane = 2 + iota
	barredVane
	outerTail
	bill
	eye
	covert
	breast
	flockBreast
	flank
)

func feather(g *geometry, a, b v3, w float32, c v3) {
	vane(g, a, b, w, c, up, flightVane)
}

// Build each vane around a curved shaft. The transverse arch catches
// light separately on both sides, including when the wing rolls.
func vane(g *geometry, a, b v3, w float32, c, normal v3, part float32) {
	delta := b.Sub(a)
	along := delta.Normalize()
	side := along.Cross(normal).Normalize()
	out := side.Cross(along)
	base := uint32(len(g.Vertices) / 12)
	profile := [...]float32{.24, .72, .96, 1, .96, .84, .19}
	if part == outerTail {
		profile = [...]float32{.32, .72, .89, 1, 1, .96, .49}
	}
	if part == covert {
		profile = [...]float32{.46, .81, 1, 1, .98, .87, .15}
	}
	for j, width := range profile {
		t := float32(j) / 6
		arch := sin(t * tau / 2)
		spine := a.Add(delta.Mul(t)).Add(out.Mul(w * .38 * arch)).Add(side.Mul(w * .23 * arch))
		slope := -w * .38 * (tau / 2) * cos(t*tau/2) / delta.Len()
		for k := -1; k <= 1; k++ {
			u := float32(k)
			p := spine.Add(side.Mul(w * width * u)).Sub(out.Mul(w * width * u * u * .23))
			n := out.Add(side.Mul(.46 * u)).Add(along.Mul(slope)).Normalize()
			col := c.Mul((.47 + .57*ramp(.03, .83, t)) * (1 + .09*u))
			if part == flank {
				col = c.Mul(.9 + .1*t)
			}
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], part, u, col[0], col[1], col[2], t)
			if j > 0 && k > -1 {
				b := base + uint32(j*3+k+1)
				g.Indices = append(g.Indices, b-4, b-3, b, b-4, b, b-1, b, b-3, b-4, b-1, b, b-4)
			}
		}
	}
}

// Stagger the rows on the curved mantle and nape. Every plume belongs
// to its parent mesh so adding detail costs no extra instances.
func mantle(g *geometry, center, size v3, tilt, brow float32, rows int, r random) {
	rot := pitch(tilt)
	for j := range rows {
		for i := -5; i <= 5; i++ {
			a := (float32(i)+.48*float32(j%2))*.236 + r.between(-.036, .036)
			z := -.44 + float32(j)*1.03/float32(rows) + r.between(-.026, .026)
			z -= brow * (1 - abs(a)*.62) * (1 - float32(j)/float32(rows))
			point := func(t float32) v3 {
				radius := float32(math.Sqrt(float64(1 - t*t)))
				p := v3{size[0] * radius * sin(a), size[1] * radius * cos(a), size[2] * t}
				return center.Add(rot.Mul4x1(p.Vec4(0)).Vec3())
			}
			n := rot.Mul4x1(v4{sin(a), cos(a), 0, 0}).Vec3()
			end := min(.944, z+r.between(.34, .46))
			color := r.choose(0x08714b, 0x187d50, 0x089358, 0x0e634d, 0x148759)
			vane(g, point(z), point(end).Add(n.Mul(.011)), .026, color, n, covert)
		}
	}
}

// Elliptical sections taper into a short hooked upper bill. Keep the
// lower mandible distinct along the gape.
func beak(g *geometry) {
	type section struct{ z, y, w, h float32 }
	const sides = 16
	for jaw, profile := range [][]section{
		{{-.164, -.018, .065, .054}, {-.212, -.014, .048, .039}, {-.258, -.024, .030, .024}, {-.283, -.040, .014, .014}, {-.287, -.057, .002, .003}},
		{{-.16, -.055, .052, .022}, {-.218, -.051, .036, .015}, {-.271, -.05, .004, .005}},
	} {
		base := uint32(len(g.Vertices) / 12)
		for j, s := range profile {
			for k := range sides {
				t := tau * float32(k) / sides
				p := v3{s.w * cos(t), s.y + s.h*sin(t), s.z}
				n := v3{cos(t), sin(t), -.38}.Normalize()
				col := rgb(0xf4b13a).Mul(.76 + .24*sin(t))
				if jaw == 1 {
					col = rgb(0xbc7320)
				}
				if j == len(profile)-1 {
					col = rgb(0x583521)
				}
				g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], bill, 0, col[0], col[1], col[2], 1)
				if j > 0 {
					l := base + uint32((j-1)*sides+k)
					r := base + uint32((j-1)*sides+(k+1)%sides)
					g.Indices = append(g.Indices, l, l+sides, r, r, l+sides, r+sides)
				}
			}
		}
	}
}

func (v *view) bird(hero bool, variant int) bird {
	var m bird
	body := shape("breast", animal)
	head := shape("head", animal)
	tail := shape("tail fan", animal)
	wing := shape("wing coverts", animal)
	tips := shape("primaries", animal)
	dark := rgb(0x1b2536)
	torso(body, hero)
	if hero {
		head.oval(v3{}, v3{.165, .166, .176}, 0x085546, 32)
		head.oval(v3{0, -.02, -.077}, v3{.154, .127, .127}, 0x102236, 18)
		head.oval(v3{0, .093, -.016}, v3{.148, .098, .16}, 0x096349, 16)
		beak(head)
		for _, s := range []float32{-1, 1} {
			head.kind = bill
			head.oval(v3{.132 * s, .013, -.081}, v3{.028, .043, .043}, 0xf6c657, 14)
			head.kind = eye
			head.oval(v3{.14 * s, .015, -.085}, v3{.027, .035, .034}, 0x75401e, 18)
			head.oval(v3{.15 * s, .015, -.085}, v3{.019, .029, .029}, 0x05090f, 18)
			head.oval(v3{.045 * s, -.004, -.217}, v3{.004, .006, .012}, 0x48301d, 10)
			head.oval(v3{.167 * s, .028, -.095}, v3{.004, .0055, .0055}, 0xffffff, 8)
		}
		nape(head)
		mantle(head, v3{0, .035, .008}, v3{.169, .162, .179}, 0, .24, 4, rng(132))
		mantle(body, v3{0, .042, .04}, v3{.167, .149, .392}, .20, 0, 9, rng(141))
		for i := -4; i <= 4; i++ {
			x := float32(i) * .042
			a := v3{x * .26, .046 - abs(x)*.22, 0}
			b := v3{x, -.085 - abs(x)*.25, .896 - abs(x)*1.17}
			if abs(x) > .097 {
				vane(tail, a, b, .049, dark, up, outerTail)
			} else {
				feather(tail, a, b, .054, rgb(0x084646))
			}
		}
		// Narrow rump plumes carry the back colours across the moving tail root.
		for i := -4; i <= 4; i++ {
			x := float32(i) * .026
			vane(tail, v3{x, .112 - x*x*4, -.164}, v3{x * .91, .044 - x*x*3, .211 - .86*abs(x)}, .033, rgb(0x087658), up, covert)
		}
		r := rng(389)
		for i := range 12 {
			f := float32(i) / 11
			a := v3{.066 + .47*f, .022 + .022*sin(3*f), -.095 + .068*f}
			b := v3{.062 + .60*f, -.065 + .031*f, .348 - .092*f + .082*sin(3*f) + r.between(-.009, .009)}
			feather(wing, a, b, .067, dark.Mul(r.between(.72, 1.16)))
			// Pale underwing coverts remain visible with the wing raised.
			vane(wing, a.Sub(up.Mul(.015)), a.Add(b.Sub(a).Mul(.69-.33*f+.07*sin(5*f))).Sub(up.Mul(.029)), .048, rgb(0x515f70), up.Mul(-1), barredVane)
			vane(wing, a.Add(up.Mul(.012)), a.Add(b.Sub(a).Mul(.86-.16*f+.05*sin(6*f))).Add(up.Mul(.022)), .052, rgb(0x172634), up, barredVane)
		}
		for j := range 3 {
			for i := range 12 {
				f := (float32(i) + .42*float32(j%2)) / 12
				h := float32(j)
				a := v3{.54 * f, .054 + .048*sin(3*f) + h*.012, -.182 + .097*f - .012*h}
				tip := a.Add(v3{.086 + .069*f, -.063 + .014*h, .31 - .075*h - .061*f + .045*sin(4*f) + r.between(-.019, .019)})
				color := []v3{rgb(0x183546), rgb(0x096354), rgb(0x148553)}[j]
				vane(wing, a, tip, .048, color.Mul(r.between(.68, 1.14)), up, covert)
			}
		}
		for i := range 10 {
			f := float32(i) / 9
			a := v3{-.071, .035 - .043*f, -.118 + f*.22}
			b := v3{.522 + .155*sin(4.6*f) - .249*f*f, -.038 - .061*f + .022*sin(5*f), -.026 + .496*f - .115*f*f}
			feather(tips, a, b, .053+.014*f, dark.Mul(r.between(.66, 1.28)))
			vane(tips, a.Add(up.Mul(.027)), a.Add(b.Sub(a).Mul(.58-.16*f)).Add(up.Mul(.045)), .046, rgb(0x135156), up, covert)
		}
	} else {
		head.ovoid(v3{}, v3{.147, .146, .168}, mgl32.Ident4(), white.Mul(.73), 14)
		head.kind = eye
		head.oval(v3{0, -.016, -.063}, v3{.148, .116, .123}, 0x182235, 12)
		for i := -3; i <= 3; i++ {
			x := float32(i) * .036
			vane(body, v3{x, .141 - x*x*3, -.148}, v3{x * .81, .108 - x*x*3, .26}, .041, white.Mul(.61+.36*cos(float32(i))), up, covert)
		}
		head.kind = bill
		head.stem(v3{0, 0, -.139}, v3{0, -.042, -.293}, .054, .005, rgb(0xe6a339), 9)
		for _, side := range []float32{-1, 1} {
			head.kind = bill
			head.oval(v3{.134 * side, .014, -.071}, v3{.021, .043, .043}, 0xffdfa1, 8)
			head.kind = eye
			head.oval(v3{.141 * side, .014, -.071}, v3{.022, .033, .033}, 0x080c12, 8)
		}
		companionFeathers(wing, tips, tail, variant)
	}
	m.body, m.head, m.tail, m.arm, m.hand = v.upload(body), v.upload(head), v.upload(tail), v.upload(wing), v.upload(tips)
	return m
}
func (v *view) birdMaterial(lead float32) gfx.MaterialID {
	if lead > 58 {
		return v.flockMat
	}
	return v.plumage
}

func (v *view) fly(p *gfx.FramePacket, b bird, root matrix, phase, energy, look float32, tint v3) {
	lift := .10 + sin(phase)*energy
	bend := -.12 + .58*energy*sin(phase-1.23)
	root = root.Mul4(at(v3{0, -.045 * lift, 0}))
	sweep := .19 * energy * (1 + cos(phase-.58))
	twist := .30 * energy * cos(phase-.35)
	material := v.birdMaterial(-root[14])
	add := func(id gfx.MeshID, m matrix) {
		p.Instances = append(p.Instances, gfx.Instance{Mesh: id, Material: material, Transform: m, Color: tint.Vec4(1)})
	}
	add(b.body, root)
	add(b.head, root.Mul4(at(v3{0, .133, -.275})).Mul4(yaw(look)))
	add(b.tail, root.Mul4(at(v3{0, .017, .264})).Mul4(pitch(.078+(.018+.105*energy)*sin(phase-.68))).Mul4(yaw(-.14*look)))
	for _, s := range []float32{-1, 1} {
		m := root.Mul4(at(v3{s * .081, .07, -.04})).Mul4(roll(s * lift)).Mul4(scale(s, 1, 1))
		add(b.arm, m)
		add(b.hand, m.Mul4(at(v3{.548, .014, .016})).Mul4(roll(bend)).Mul4(yaw(-sweep)).Mul4(pitch(twist)))
	}
}

// At flock distances the entire bird spans only a few pixels. Bake the
// wing cycle into shared silhouettes so each distant bird costs one instance.
func distantBird(stroke float32) *geometry {
	g := shape("distant flock", animal)
	g.ovoid(v3{0, .025, -.04}, v3{.15, .17, .49}, pitch(.15), white, 8)
	g.kind = flightVane
	g.quad(v3{-.045, 0, .2}, v3{.045, 0, .2}, v3{.129, -.106, .92}, v3{-.129, -.106, .92}, rgb(0x465471), true)
	g.kind = animal
	lift := .10 + .69*stroke
	for _, side := range []float32{-1, 1} {
		root := v3{side * .06, .07, 0}
		elbow := root.Add(v3{side * .58 * cos(lift), .58 * sin(lift), 0})
		tip := elbow.Add(v3{side * .63 * cos(lift-.17), .63 * sin(lift-.17), .13})
		a, b := elbow.Add(v3{0, 0, -.11}), elbow.Add(v3{0, 0, .25})
		g.quad(root.Add(v3{0, 0, -.16}), a, b, root.Add(v3{0, 0, .32}), white, true)
		g.kind = flightVane
		g.quad(a, tip, tip.Add(v3{-side * .22, 0, .17}), b, rgb(0x394560), true)
		g.kind = animal
	}
	return g
}

type companion struct {
	dx, dy, gap, rate, phase, size float32
	tint                           v3
	flock                          int
}

func birds(seed uint64, count int) []companion {
	r := rng(seed ^ 88)
	flock := make([]companion, count)
	for i := range flock {
		j := i % 9
		c := companion{r.between(-4, 4), r.between(-2, 3), r.between(0, 10), r.between(8, 14), r.between(0, tau), r.between(.24, .56), r.choose(0xef431e, 0x2399bd, 0xe2ac29, 0x315994, 0x159965, 0xe45527), j}
		if i < 6 {
			c.gap = float32(i)*1.1 + 2.4
			c.dx = -3.45 + float32(i%2)*6.7
			c.dy = float32(i%3)*.53 - .2
			c.size = .55
		}
		flock[i] = c
	}
	return flock
}
func (v *view) flock(p *gfx.FramePacket, f flight, h float32) {
	clearance := max(h-v.stream.ground(v.l.path(f.distance), f.distance)-18, 0) * .25
	t := f.clock
	// Nine groups share their heading and formation drift, independent of population.
	type formation struct{ lead, across, rise, bank, heading float32 }
	var groups [9]formation
	for i := range groups {
		j := float32(i)
		wave := sin(.66*t + 2.38*j)
		groups[i] = formation{13 + j*8 + 5*sin(.49*t+j), wave * mix(3, 18, j/8), .73 + j*.15 + sin(.9*t+j*2) - clearance, .35 * wave, -.38 * cos(t*.66+2.38*j)}
	}
	for i, b := range v.friends {
		group := groups[b.flock]
		lead := group.lead + b.gap
		across := group.across + b.dx
		y := b.dy + group.rise
		if i < 6 {
			lead = b.gap + .73*sin(t*.81+b.phase)
			across = b.dx + sin(.91*t+b.phase)*.78
			y = b.dy + .5*sin(.86*t+b.phase)
		}
		d := f.distance + float64(lead)
		x := v.l.path(d) + across + .6*sin(t+b.phase)
		floor := v.stream.ground(x, d)
		altitude := max(floor+6, h+y)
		if i >= 6 {
			altitude = max(altitude, floor+12+abs(across)*.49)
		}
		bank := group.bank + .13*sin(t+b.phase)
		heading := group.heading + .18*sin(t+b.phase)
		m := at(v3{x, altitude, -lead}).Mul4(yaw(heading)).Mul4(roll(bank)).Mul4(uniform(b.size))
		energy := .08 + .61*clamp(1.3*sin(t*1.77+b.phase)+.4, 0, 1)
		phase := t*b.rate + b.phase
		if lead > 32 {
			pose := int(6.5 + 6*sin(phase)*energy/.69)
			mat := v.birdMaterial(lead)
			p.Instances = append(p.Instances, gfx.Instance{Mesh: v.distant[pose], Material: mat, Transform: m, Color: b.tint.Vec4(1)})
		} else {
			model := v.other[0]
			if i < 6 {
				model = v.other[1+i%2]
			}
			v.fly(p, model, m, float32(math.Mod(float64(phase), tau)), energy, -.33*bank, b.tint)
		}
	}
}
