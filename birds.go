package main

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/trogon/core/contracts/gfx"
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
	hood
	glint
	downFeather
)

// Build each vane around a curved shaft. The transverse arch catches
// light separately on both sides, including when the wing rolls.
func vane(g *geometry, a, b v3, w float32, c, normal v3, part float32) {
	delta := b.Sub(a)
	along := delta.Normalize()
	side := along.Cross(normal).Normalize()
	out := side.Cross(along)
	base := uint32(len(g.Vertices) / 12)
	profile := [...]float32{.28, .74, .95, 1, .97, .89, .32}
	if part == outerTail {
		profile = [...]float32{.37, .72, .93, 1, 1, .99, .74}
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
			// Round the tip and rake its corner on the trailing side.
			if j == 6 && (part == flightVane || part == outerTail) {
				p = p.Sub(along.Mul(w * (.23*u*u + .12*u)))
			}
			n := out.Add(side.Mul(.46 * u)).Add(along.Mul(slope)).Normalize()
			col := c.Mul((.47 + .57*ramp(.03, .83, t)) * (1 + .09*u))
			g.Vertices = append(g.Vertices, p[0], p[1], p[2], n[0], n[1], n[2], part, u, col[0], col[1], col[2], t)
			if j > 0 && k > -1 {
				b := base + uint32(j*3+k+1)
				g.Indices = append(g.Indices, b-4, b-3, b, b-4, b, b-1, b, b-3, b-4, b-1, b, b-4)
			}
		}
	}
}

// Elliptical sections taper into a short hooked upper bill. Keep the
// lower mandible distinct along the gape.
func beak(g *geometry) {
	type section struct{ z, y, w, h float32 }
	const sides = 24
	for jaw, profile := range [][]section{
		{{-.183, -.021, .073, .047}, {-.226, -.014, .057, .036}, {-.277, -.021, .035, .025}, {-.308, -.038, .014, .014}, {-.313, -.057, .002, .003}},
		{{-.181, -.068, .058, .021}, {-.235, -.065, .041, .014}, {-.294, -.054, .004, .004}},
	} {
		base := uint32(len(g.Vertices) / 12)
		for j, s := range profile {
			for k := range sides {
				t := tau * float32(k) / sides
				p := v3{s.w * cos(t), s.y + s.h*sin(t), s.z}
				n := v3{cos(t), sin(t), -.38}.Normalize()
				col := rgb(0xdda850).Mul(.76 + .24*sin(t))
				if jaw == 1 {
					col = rgb(0x98642f)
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
	torso(body, hero)
	if hero {
		trogonHead(head)
		trogonTail(tail)
		trogonWing(wing, tips)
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

func (v *view) fly(p *gfx.FramePacket, birdID uint64, b bird, root matrix, phase, energy, look float32, tint v3) {
	lift := .10 + sin(phase)*energy
	bend := -.12 + .58*energy*sin(phase-1.23)
	// The body rises as the wings press down. Fold the hands on
	// recovery, then extend them for the next power stroke.
	recovery := energy * ramp(-.36, .95, cos(phase))
	root = root.Mul4(at(v3{0, -.046 * lift, 0})).Mul4(pitch(.058 * energy * cos(phase-.35)))
	sweep := .065 + .39*recovery
	twist := .33 * energy * cos(phase-.35)
	bend -= .44 * recovery
	material := v.birdMaterial(-root[14])
	// Seven articulated parts per bird. The eighth slot is reserved for
	// the distant mesh, so LOD changes never reuse a wing transform.
	part := birdID * 8
	add := func(id gfx.MeshID, m matrix) {
		part++
		p.Instances = append(p.Instances, gfx.Instance{MotionID: part, Mesh: id, Material: material, Transform: m, Color: tint.Vec4(1)})
	}
	add(b.body, root)
	neck := v3{0, .133, -.275}
	if b == v.hero {
		neck = v3{0, .107, -.326}
	}
	add(b.head, root.Mul4(at(neck)).Mul4(yaw(look)))
	add(b.tail, root.Mul4(at(v3{0, .017, .264})).Mul4(pitch(-.012+(.014+.072*energy)*sin(phase-1.14))).Mul4(yaw(-.14*look)))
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
	t := float32(math.Mod(f.clock, 100*tau))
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
		phase := float32(math.Mod(f.clock*float64(b.rate), tau)) + b.phase
		if lead > 32 {
			pose := int(6.5 + 6*sin(phase)*energy/.69)
			mat := v.birdMaterial(lead)
			p.Instances = append(p.Instances, gfx.Instance{MotionID: uint64(i+2) * 8, Mesh: v.distant[pose], Material: mat, Transform: m, Color: b.tint.Vec4(1)})
		} else {
			model := v.other[0]
			if i < 6 {
				model = v.other[1+i%2]
			}
			v.fly(p, uint64(i+1), model, m, float32(math.Mod(float64(phase), tau)), energy, -.33*bank, b.tint)
		}
	}
}
