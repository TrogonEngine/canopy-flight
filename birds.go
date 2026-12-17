package main

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

type bird struct{ body, head, tail, arm, hand gfx.MeshID }

func feather(g *geometry, a, b v3, w float32, c v3) {
	// Curved vanes meet at a raised shaft. Local UVs follow each
	// feather independently so the fine barbs move with the wing.
	delta := b.Sub(a)
	side := delta.Cross(up).Normalize()
	base := uint32(len(g.Vertices) / 12)
	for j, width := range [...]float32{.21, .76, 1, .94, .79, .55, .06} {
		t := float32(j) / 6
		spine := a.Add(delta.Mul(t)).Add(up.Mul(w * .34 * sin(t*tau/2)))
		for k := -1; k <= 1; k++ {
			u := float32(k)
			p := spine.Add(side.Mul(w * width * u)).Sub(up.Mul(w * width * abs(u) * .25))
			n := up.Add(side.Mul(.4 * u)).Add(delta.Normalize().Mul((t - .5) * .24)).Normalize()
			col := c.Mul(.67 + .33*t + .1*u)
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], float32(animal), u, col[0], col[1], col[2], t)
			if j > 0 && k > -1 {
				b := base + uint32(j*3+k+1)
				g.Indices = append(g.Indices, b-4, b-3, b, b-4, b, b-1, b, b-3, b-4, b-1, b, b-4)
			}
		}
	}
}
func (v *view) bird(hero bool) bird {
	var m bird
	body := shape("breast", animal)
	head := shape("head", animal)
	tail := shape("tail fan", animal)
	wing := shape("wing coverts", animal)
	tips := shape("primaries", animal)
	dark := rgb(0x10213b)
	if hero {
		body.ovoid(v3{0, -.045, .04}, v3{.158, .173, .391}, pitch(.17), rgb(0xe82a19), 18)
		body.ovoid(v3{0, .043, .04}, v3{.157, .142, .4}, pitch(.12), rgb(0x009f88), 20)
		body.oval(v3{0, .035, -.148}, v3{.179, .167, .18}, 0x063945, 18)
		body.oval(v3{0, -.048, -.096}, v3{.17, .13, .097}, 0xfff4d2, 14)
		head.oval(v3{}, v3{.165, .166, .176}, 0x007b6c, 32)
		head.oval(v3{0, -.02, -.077}, v3{.154, .127, .127}, 0x102236, 18)
		head.oval(v3{0, .093, -.016}, v3{.148, .098, .16}, 0x00ae7e, 16)
		head.stem(v3{0, -.014, -.177}, v3{0, -.049, -.332}, .071, .005, rgb(0xffba21), 10)
		for _, s := range []float32{-1, 1} {
			head.oval(v3{.132 * s, .013, -.081}, v3{.031, .05, .05}, 0xffbf36, 14)
			head.oval(v3{.14 * s, .015, -.085}, v3{.032, .037, .037}, 0x060e18, 14)
			head.oval(v3{.17 * s, .026, -.086}, v3{.006, .009, .01}, 0xffffff, 8)
			for i := range 5 {
				f := float32(i)
				feather(head, v3{s * .018 * f, .17 - .006*f, 0}, v3{s * .022 * f, .155 - .018*f, .205 - .017*f}, .033, rgb(0x12c499))
			}
		}
		for j := range 5 {
			for i := -3; i <= 3; i++ {
				x := float32(i) * .035
				a := v3{x, .191 - .005*float32(j) - x*x*3, .064*float32(j) - .14}
				feather(body, a, a.Add(v3{x * .2, -.021, .166}), .032, []v3{rgb(0x05b397), rgb(0x119595)}[(i+j+3)%2])
			}
		}
		for i := -4; i <= 4; i++ {
			x := float32(i) * .043
			a := v3{x * .22, .055 - abs(x)*.33, 0}
			b := v3{x, -.10, .93 - abs(x)*1.8}
			feather(tail, a, b, .052, dark)
			if abs(x) > .098 {
				feather(tail, a.Add(b.Sub(a).Mul(.69)).Add(up.Mul(.003)), b.Add(up.Mul(.003)), .045, rgb(0xfff9dd))
			} else {
				feather(tail, a.Add(up.Mul(.008)), b.Add(up.Mul(.008)), .055, rgb(0x007779))
			}
		}
		for i := range 11 {
			f := float32(i) / 10
			a := v3{.385 + f*.19, .002, -.087 + f*.033}
			b := v3{.04 + f*.69, -.05, .40 - .12*f}
			feather(wing, a, b, .083, dark)
		}
		for i := range 10 {
			f := float32(i) / 9
			a := v3{.05 + f*.5, .006 * f, -.132 + .085*f}
			b := v3{.1 + f*.56, -.005, .295 - .086*f}
			feather(wing, a, b, .066, rgb(0x173650))
			for j := range 4 {
				u := .42 + float32(j)*.14
				m := a.Add(b.Sub(a).Mul(u)).Add(up.Mul(.006))
				wing.quad(m, m.Add(v3{.053, 0, -.009}), m.Add(v3{.056, 0, .004}), m.Add(v3{0, 0, .014}), rgb(0xeaf4d4), true)
			}
		}
		for j := range 3 {
			for i := range 11 {
				f := float32(i) * .05
				q := v3{f, .051 + float32(j)*.01, -.16 + f*.14 - float32(j)*.029}
				feather(wing, q, q.Add(v3{.15, -.025, .25 - float32(j)*.045}), .066, []v3{rgb(0x07626f), rgb(0x009885), rgb(0x20bb9c)}[j])
			}
		}
		for i := range 10 {
			f := float32(i) / 9
			a := v3{0, .025 - .035*f, -.115 + f*.21}
			b := v3{.645 - .44*f*f, -.062 * f, .046 + .32*f}
			feather(tips, a, b, .053, []v3{rgb(0x091830), rgb(0x172949), rgb(0x213c57)}[i%3])
			feather(tips, a.Add(up.Mul(.01)), a.Add(b.Sub(a).Mul(.46)).Add(up.Mul(.012)), .047, rgb(0x02677d))
		}
	} else {
		body.ovoid(v3{}, v3{.15, .145, .398}, pitch(.15), white, 14)
		head.ovoid(v3{}, v3{.152, .152, .16}, mgl32.Ident4(), white, 14)
		head.stem(v3{0, 0, -.11}, v3{0, -.05, -.289}, .066, .003, rgb(0xffd330), 9)
		for _, side := range []float32{-1, 1} {
			head.oval(v3{.132 * side, .014, -.071}, v3{.026, .038, .035}, 0x111827, 8)
		}
		for i := -2; i <= 2; i++ {
			x := float32(i) * .058
			feather(tail, v3{x * .4, 0, 0}, v3{x, -.115, .8 - abs(x)}, .053, white.Mul(.64))
		}
		for i := range 7 {
			u := float32(i) / 6
			feather(wing, v3{.55 * u, .035, -.17 + .055*u}, v3{.08 + .56*u, -.026, .32 - .11*u}, .088, white)
			feather(wing, v3{.55 * u, .055, -.16 + .055*u}, v3{.07 + .57*u, .039, .125 - .06*u}, .072, rgb(0xffcf6b))
			feather(tips, v3{0, .014, -.11 + .045*u}, v3{.61 - .36*u*u, -.044 * u, .07 + .29*u}, .082, rgb(0x3573b8))
		}
	}
	m.body, m.head, m.tail, m.arm, m.hand = v.upload(body), v.upload(head), v.upload(tail), v.upload(wing), v.upload(tips)
	return m
}
func (v *view) fly(p *gfx.FramePacket, b bird, root matrix, phase, energy, look float32, tint v3) {
	lift := .10 + sin(phase)*energy
	bend := -.17 + .44*energy*sin(phase-1.2)
	root = root.Mul4(at(v3{0, -.045 * lift, 0}))
	add := func(id gfx.MeshID, m matrix) { p.Instances = append(p.Instances, v.instance(id, m, tint)) }
	add(b.body, root)
	add(b.head, root.Mul4(at(v3{0, .105, -.261})).Mul4(yaw(look)))
	add(b.tail, root.Mul4(at(v3{0, .017, .264})).Mul4(pitch(.09+.076*sin(phase-.68))).Mul4(yaw(-.14*look)))
	for _, s := range []float32{-1, 1} {
		m := root.Mul4(at(v3{s * .081, .07, -.04})).Mul4(roll(s * lift)).Mul4(scale(s, 1, 1))
		add(b.arm, m)
		add(b.hand, m.Mul4(at(v3{.548, .014, .016})).Mul4(roll(bend)))
	}
}

// At flock distances the entire bird spans only a few pixels. Bake the
// wing cycle into shared silhouettes so each distant bird costs one instance.
func distantBird(stroke float32) *geometry {
	g := shape("distant flock", animal)
	g.ovoid(v3{0, .025, -.04}, v3{.15, .17, .49}, pitch(.15), white, 8)
	g.blade(v3{0, 0, .18}, v3{0, -.02, .69}, v3{0, -.08, 1.08}, v3{.125, 0, 0}, white.Mul(.68))
	lift := .10 + .69*stroke
	for _, side := range []float32{-1, 1} {
		root := v3{side * .06, .07, 0}
		elbow := root.Add(v3{side * .58 * cos(lift), .58 * sin(lift), 0})
		tip := elbow.Add(v3{side * .63 * cos(lift-.17), .63 * sin(lift-.17), .13})
		a, b := elbow.Add(v3{0, 0, -.11}), elbow.Add(v3{0, 0, .25})
		g.quad(root.Add(v3{0, 0, -.16}), a, b, root.Add(v3{0, 0, .32}), white, true)
		g.quad(a, tip, tip.Add(v3{-side * .18, 0, .19}), b, rgb(0x1b5b95), true)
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
		c := companion{r.between(-4, 4), r.between(-2, 3), r.between(0, 10), r.between(8, 14), r.between(0, tau), r.between(.24, .56), r.choose(0xff421d, 0x19b5da, 0xffbd24, 0x2264b7, 0x0dcf88, 0xff6530), j}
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
			p.Instances = append(p.Instances, v.instance(v.distant[pose], m, b.tint))
		} else {
			v.fly(p, v.other, m, float32(math.Mod(float64(phase), tau)), energy, 0, b.tint)
		}
	}
}
