package main

import (
	"github.com/trogonengine/core/contracts/gfx"
	"math"
)

const strip = 32

type valley struct {
	seed  uint64
	phase float64
}

func landscape(seed uint64) valley { return valley{seed, float64(rng(seed).between(-.5, .5))} }
func (l valley) path(d float64) float32 {
	return float32(6*math.Sin(.029*d+l.phase) + 2.8*math.Sin(.061*d+1) + 4*math.Sin(.0137*d))
}
func (l valley) width(d float64) float32 {
	return float32(5.6 + 1.1*math.Sin(d*.06+l.phase) + .8*math.Sin(d*.13))
}
func trunk(r random) *geometry {
	g := shape("buttress fig", leaf)
	b := r.between(-.09, .09)
	g.stem(v3{0, -.12, 0}, v3{b * .4, .36, 0}, .061, .027, rgb(0x43302b), 7)
	g.stem(v3{b * .4, .36, 0}, v3{b, 1, 0}, .028, .009, rgb(0x534233), 6)
	for i := range 5 {
		a := float32(i) * tau / 5
		g.stem(v3{0, .18, 0}, polar(a, .18, -.055), .029, .012, rgb(0x38412c), 4)
		g.stem(v3{b * .68, .63, 0}, polar(a, .124, .939), .018, .005, rgb(0x544430), 4)
	}
	return g
}

// Clustered sprays catch light above a darker interior crown.
func crown(r random, detail bool) *geometry {
	g := shape("broadleaf crown", leaf)
	g.ovoid(v3{0, -.04, 0}, v3{.87, .42, .85}, yaw(.5), white.Mul(.48), 8)
	for i := range 9 {
		a := float32(i) * 2.39996
		d := r.between(.12, .82)
		c := polar(a, d, .32-d*.36+r.between(-.15, .12))
		s := r.between(.35, .68)
		hue := v3{1, .99, .89}.Mul(r.between(.63, 1.25))
		g.ovoid(c, v3{s, s * .59, s * .89}, yaw(a), hue, 6)
		if !detail {
			continue
		}
		for j := range 10 {
			angle := a + float32(j)*2.39996
			root := c.Add(polar(angle, r.between(.12, .42), r.between(.02, .28)))
			mid := root.Add(polar(angle, .26, .09))
			g.blade(root, mid, root.Add(polar(angle, .55, -.04)), polar(angle+tau/4, .092, 0), hue.Mul(r.between(.75, 1.6)))
		}
	}
	return g
}

// Individual pinnae along a bent central spine give the palm a broken silhouette.
func palm(r random, detail bool) *geometry {
	g := shape("palm rosette", leaf)
	for i := range 12 {
		a := float32(i) * 2.39996
		l := r.between(.77, 1.18)
		slope := float32(i%4)*.22 - .63
		side := polar(a+tau/4, 1, 0)
		path := func(t float32) v3 { return polar(a, t*l, t*(1-t)*1.27+t*slope) }
		c := white.Mul(r.between(.62, 1.32))
		if !detail {
			g.blade(path(0), path(.5), path(1), side.Mul(.14), c)
			continue
		}
		for j := range 10 {
			t := float32(j) * .09
			p, q := path(t), path(t+.1)
			g.quad(p.Sub(side.Mul(.018)), p.Add(side.Mul(.018)), q.Add(side.Mul(.015)), q.Sub(side.Mul(.015)), c, true)
			for _, sign := range []float32{-1, 1} {
				w := side.Mul(sign * (.06 + .13*sin(t*3.14)))
				end := path(t + .18).Add(w).Sub(up.Mul(.09))
				g.quad(p, q, end, end.Sub(polar(a, .075, .015)), c.Mul(r.between(.7, 1.15)), true)
			}
		}
	}
	return g
}
func fern(r random) *geometry {
	g := shape("wild ginger", leaf)
	for i := range 11 {
		a := float32(i) * 2.4
		h := r.between(.42, 1.35)
		g.blade(v3{}, polar(a, .39, h*.78), polar(a, r.between(.55, 1.16), h*.59), polar(a+tau/4, .146, 0), white.Mul(r.between(.56, 1.32)))
	}
	return g
}
func creeper(r random) *geometry {
	g := shape("hanging vines", leaf)
	for i := range 4 {
		x := r.between(-.18, .18)
		l := r.between(.38, 1)
		prev := v3{x, 0, 0}
		for j := 1; j <= 10; j++ {
			y := -l * float32(j) * .1
			p := v3{x + .038*sin(y*9+float32(i)), y, .017 * sin(y*15)}
			g.quad(prev, p, p.Add(v3{.006, 0, 0}), prev.Add(v3{.006, 0, 0}), white.Mul(.3), true)
			g.blade(p, p.Add(v3{.031, -.035, 0}), p.Add(v3{.04, -.08, 0}), v3{.024, 0, .016}, white)
			prev = p
		}
	}
	return g
}
func flower(r random) *geometry {
	g := shape("blossoms", leaf)
	for i := range 23 {
		a := float32(i) * 2.39996
		root := polar(a, r.between(.08, .9), r.between(-.08, .31))
		for j := range 4 {
			b := float32(j) * tau / 4
			g.blade(root, root.Add(polar(b, .088, .095)), root.Add(polar(b, .2, .15)), polar(b+tau/4, .084, 0), white.Mul(r.between(.68, 1.3)))
		}
	}
	return g
}

type nursery struct {
	trunks                                                     [2]gfx.MeshID
	crowns                                                     [3]gfx.MeshID
	simple, palmClose, palmFar, vines, plants, flowers, pebble gfx.MeshID
	material                                                   gfx.MaterialID
}

func (v *view) grow(l valley) nursery {
	r := rng(l.seed)
	trunks := [2]gfx.MeshID{v.upload(trunk(r)), v.upload(trunk(r))}
	crowns := [3]gfx.MeshID{v.upload(crown(r, true)), v.upload(crown(r, true)), v.upload(crown(r, true))}
	simple := v.upload(crown(r, false))
	palmClose, palmFar := v.upload(palm(r, true)), v.upload(palm(r, false))
	vines, plants, flowers := v.upload(creeper(r)), v.upload(fern(r)), v.upload(flower(r))
	stone := shape("moss stone", rock)
	stone.ovoid(v3{}, v3{1, .71, .95}, pitch(.41), white, 8)
	pebble := v.upload(stone)
	return nursery{trunks, crowns, simple, palmClose, palmFar, vines, plants, flowers, pebble, v.material}
}
func (n nursery) populate(chunk *grove, l valley) {
	r := rng(l.seed + uint64(chunk.number)*0x9e3779b97f4a7c15)
	trunks, crowns, simple, palmClose, palmFar, vines, plants, flowers, pebble := n.trunks, n.crowns, n.simple, n.palmClose, n.palmFar, n.vines, n.plants, n.flowers, n.pebble
	start := float64(chunk.number * strip)
	add := func(id, low gfx.MeshID, root v3, s, a float32, c v3) {
		t := at(root).Mul4(yaw(a)).Mul4(uniform(s))
		obj := gfx.Instance{Mesh: id, Material: n.material, Transform: t, Color: c.Vec4(1)}
		chunk.near = append(chunk.near, obj)
		if low != 0 {
			obj.Mesh = low
			chunk.far = append(chunk.far, obj)
		}

	}
	for _, side := range []float32{-1, 1} {
		for j := range 165 {
			z := -r.between(0, strip)
			dist := start - float64(z)
			d := r.between(1.1, 54)
			if j < 28 {
				d = r.between(1.2, 7.2)
			}
			x := l.path(dist) + side*(l.width(dist)+d)
			root := v3{x, chunk.height(x, -z) - .35, z}
			if root[1] <= 0 {
				continue
			}
			h := r.between(8, 22) + 2*sin(.83*x+float32(math.Mod(dist, 350))*.05)
			a := r.between(0, tau)
			s := min(h*r.between(.18, .36), d+1.45)
			id := crowns[r.IntN(3)]
			low := simple
			color := r.choose(0x35854d, 0x217457, 0x40954c, 0x256846, 0x8ab941, 0x54a844, 0x207d65, 0x649a36)
			isPalm := r.Float32() < .26
			if isPalm {
				id, low = palmClose, palmFar
				color = r.choose(0x81bf38, 0x62ac37, 0x3c9940, 0x5aad57)
				s = min(d+1.5, r.between(2.65, 5.2))
			}
			if d > 16 {
				id = low
			}
			top := root.Add(up.Mul(h * .96))
			add(trunks[j%2], trunks[j%2], root, h, a, white.Mul(r.between(.54, 1.5)))
			add(id, low, top, s, a, color)
			if !isPalm && d < 13 {
				if r.Float32() < .5 {
					add(vines, 0, top.Add(v3{-side * s * .65, 0, 0}), r.between(3.2, 8.2), a, r.choose(0x72a938, 0x578937))
				}
				if r.Float32() < .38 {
					add(flowers, 0, top.Add(v3{-side * s * .51, s * .33, 0}), s*.75, a, r.choose(0xff5a33, 0xfe5289, 0xffbf32))
				}
			}
			if d < 10 && j%2 == 0 {
				v := root.Add(up.Mul(.56 * h))
				add(plants, 0, v, 2.15, a, r.choose(0x0f6638, 0x5b952d))
				add(vines, 0, v, r.between(1, 4), a, r.choose(0x0b613d, 0x398435))
			}
			chunk.trees++
		}
		for j := range 42 {
			z := -r.between(0, strip)
			dist := start - float64(z)
			x := l.path(dist) + side*r.between(3.3, 7)
			h := chunk.height(x, -z)
			if h <= 0 {
				continue
			}
			a := r.between(0, tau)
			rise := r.between(1.6, 5.4)
			add(trunks[j%2], 0, v3{x, h - .3, z}, rise, a, white)
			add(palmFar, 0, v3{x, h + rise - .46, z}, r.between(1.1, 3.3), a, r.choose(0x63a535, 0x196d47, 0x82af30))
		}
		for j := range 355 {
			z := -r.between(0, strip)
			dist := start - float64(z)
			d := r.between(-5.9, 5)
			x := l.path(dist) + side*(l.width(dist)+d)
			root := v3{x, chunk.height(x, -z), z}
			a := r.between(0, tau)
			if root[1] <= 0 {
				continue
			}
			if j%10 == 0 {
				add(pebble, 0, root, r.between(.27, 1.1), a, r.choose(0x63765b, 0x344e47, 0x506259))
				continue
			}
			size := r.between(.47, 2.6)
			add(plants, 0, root, size, a, r.choose(0x136644, 0x7fa52c, 0x439b3d, 0x166058))
			if j%13 == 0 {
				add(flowers, 0, root.Add(up.Mul(size*.74)), .73, a, r.choose(0xff371a, 0xff9513, 0xff3274))
			}
		}
	}
}
