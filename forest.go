package main

import (
	"math"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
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
func simpleCrown(r random) *geometry {
	g := shape("broadleaf crown", leaf)
	const count, segments = 21, 1
	for i := range count {
		a := float32(i)*2.39996 + r.between(-.21, .21)
		t := float32(i) / float32(count)
		base := polar(a, r.between(.02, .17), -.33+.83*t)
		length := r.between(.84, 1.36) * (1 - .46*t*t*t)
		w := r.between(.28, .48) * 1.34
		color := v3{1, .99, .93}.Mul(r.between(.63, 1.35) * (.66 + .46*t))
		g.frond(base, a, length, r.between(-.32, .09)+t*.22, r.between(.06, .28), w, r.between(-.25, .25), color, segments)
	}
	return g
}

func palm(r random, detail bool) *geometry {
	var m *gfx.MeshData
	var err error
	if detail {
		m, err = render.PalmCrown(r.Uint64(), 18, 19)
	} else {
		m, err = render.PalmCrownCards(r.Uint64(), 18, 6)
	}
	if err != nil {
		panic(err)
	}
	g := shape("palm rosette", leaf)
	g.MeshData = *m
	// The masked fronds retain tangent.xyz for the folded leaf normals.
	for i := 0; i < len(g.Vertices); i += 12 {
		v := g.Vertices[i : i+12]
		t := v[7]
		shade := (.52 + .61*t) * (.89 + .24*v[1])
		if detail {
			v[8], v[9], v[10], v[11] = shade*(1.18-.25*v[1]), shade, shade*.78, 3
		} else {
			v[11] = shade
		}
	}
	return g
}
func fern(r random) *geometry {
	g := shape("tree fern", leaf)
	for i := range 11 {
		a := float32(i) * 2.4
		h := r.between(.42, 1.35)
		g.frond(v3{}, a, r.between(.55, 1.16), h*.52, .32, .18, .06, white.Mul(r.between(.56, 1.32)), 2)
	}
	return g
}
func creeper(seed uint64) *geometry {
	m, err := render.HangingVine(seed, 4, 12)
	if err != nil {
		panic(err)
	}
	for i := 0; i < len(m.Vertices); i += 12 {
		v := m.Vertices[i : i+12]
		shade := .51 + .25*v[4] + .21*v[7]
		v[8], v[9], v[10], v[11] = shade*.82, shade, shade*.59, 3
	}
	return &geometry{MeshData: *m}
}
func flower(r random) *geometry {
	g := shape("blossoms", leaf)
	for i := range 19 {
		a := float32(i) * 2.39996
		root := polar(a, r.between(.08, .77), r.between(-.08, .31))
		size := r.between(.095, .16)
		tilt := r.between(.15, 1.15)
		rot := yaw(a).Mul4(pitch(tilt))
		for j := range 5 {
			b := float32(j)*tau/5 + a
			c := v3{1.3, 1.1, .7}.Mul(r.between(.86, 1.43))
			point := func(t float32) v3 {
				d := polar(b, size*(.67+.34*cos(t)), size*(.32+.13*cos(t)))
				d = d.Add(polar(b+tau/4, .34*size*sin(t), 0))
				return root.Add(rot.Mul4x1(d.Vec4(0)).Vec3())
			}
			prev := point(-2.08)
			for k := 1; k <= 5; k++ {
				next := point(-2.08 + 4.16*float32(k)/5)
				g.triangle(root, prev, next, c, true)
				prev = next
			}
		}
		g.ovoid(root.Add(rot.Mul4x1(v4{0, .13 * size, 0, 0}).Vec3()), v3{.2, .22, .2}.Mul(size), rot, v3{2.7, 1.9, .3}, 4)
	}
	return g
}

type nursery struct {
	imports                                                    *[4]forestTree
	fern                                                       gfx.MaterialID
	stand                                                      gfx.MeshID
	canopyMat                                                  [2]gfx.MaterialID
	standMat                                                   gfx.MaterialID
	groupDistant                                               bool
	palmTrunk, distantTrunk                                    gfx.MeshID
	branches                                                   [3]branchTree
	branchMat                                                  gfx.MaterialID
	simple, palmClose, palmFar, vines, plants, flowers, pebble gfx.MeshID
	material, broad, palm, palmMask                            gfx.MaterialID
}

func (v *view) grow(l valley, grouped, imported bool) nursery {
	r := rng(l.seed)
	simple := v.upload(simpleCrown(r))
	palmFar := v.upload(palm(rng(l.seed), false))
	palmClose := palmFar
	if !v.fast {
		palmClose = v.upload(palm(rng(l.seed), true))
	}
	vines, plants, flowers := v.upload(creeper(l.seed)), v.upload(fern(r)), v.upload(flower(r))
	stone := shape("moss stone", rock)
	stone.ovoid(v3{}, v3{1, .71, .95}, pitch(.41), white, 16)
	for i := 0; i < len(stone.Vertices); i += 12 {
		p := stone.Vertices[i : i+12]
		s := .94 + .08*sin(4*p[0]+3*p[1])*sin(3*p[2]-p[1])
		p[0] *= s
		p[1] *= s
		p[2] *= s
	}
	pebble := v.upload(stone)
	n := nursery{
		standMat: v.material, groupDistant: grouped,
		palmTrunk: v.upload(trunk(r, true)), distantTrunk: v.upload(trunk(r, false)),
		simple: simple, palmClose: palmClose, palmFar: palmFar,
		vines: vines, plants: plants, flowers: flowers, pebble: pebble,
		material: v.wood,
	}
	if v.err == nil {
		n.palm, v.err = v.r.CreateMaterial(&gfx.MaterialDesc{Label: "modeled foliage", Shader: program, DoubleSided: true,
			Wind:   gfx.WindBend{Sway: .46, Flutter: .27},
			Params: gfx.MaterialParams{BaseColor: white.Vec4(1)}})
	}
	// The same two masks serve four wind and placement modes.
	broad := v.uploadMask(foliageMap(false), false)
	frond := v.uploadMask(foliageMap(true), false)
	relief := []string{"LEAF_RELIEF"}
	n.broad = v.leafMaterial(broad, gfx.WindBend{Sway: .5, Flutter: .53}, false, relief)
	n.branchMat = v.leafMaterial(broad, gfx.WindBend{Bend: .54, Flutter: .16}, false, relief)
	n.palmMask = v.leafMaterial(frond, gfx.WindBend{Sway: .46, Flutter: .27}, false, relief)
	n.fern = v.leafMaterial(frond, gfx.WindBend{Flutter: .28}, false, relief)
	for i := range n.branches {
		t := &n.branches[i]
		seed := l.seed + uint64(i)*0x9e3779b97f4a7c15
		t.farWood, t.farLeaves, t.tips = v.growBroadleaf(seed, 7+i, false)
		t.wood, t.leaves = t.farWood, t.farLeaves
		if !v.fast {
			t.wood, t.leaves, _ = v.growBroadleaf(seed, 7+i, true)
		}
	}
	if imported && v.err == nil {
		n.imports, v.err = v.loadTrees()
	}
	if grouped {
		n.stand = v.upload(standMesh())
		for i := range n.canopyMat {
			n.canopyMat[i] = v.maskedLeaves(standMap(i == 1), gfx.WindBend{Flutter: .24}, true)
		}
	}
	return n
}
func (n nursery) populate(chunk *grove, l valley) {
	r := rng(l.seed + uint64(chunk.number)*0x9e3779b97f4a7c15)
	simple, palmClose, palmFar, vines, plants, flowers, pebble := n.simple, n.palmClose, n.palmFar, n.vines, n.plants, n.flowers, n.pebble
	start := float64(chunk.number * strip)
	if n.imports != nil {
		n.plantTrees(chunk, l)
	}
	place := func(id, low gfx.MeshID, t matrix, c v3) {
		mat := n.standMat
		switch id {
		case n.distantTrunk, n.palmTrunk:
			mat = n.material
		case simple:
			mat = n.broad
		case plants:
			mat = n.fern
		case palmFar:
			mat = n.palmMask
		case palmClose, vines:
			mat = n.palm
		}
		obj := gfx.Instance{Mesh: id, Material: mat, Transform: t, Color: c.Vec4(1)}
		chunk.near = append(chunk.near, obj)
		if low != 0 {
			obj.Mesh = low
			if low == palmFar {
				obj.Material = n.palmMask
			}
			chunk.far = append(chunk.far, obj)
		}
	}
	add := func(id, low gfx.MeshID, root v3, s, a float32, c v3) {
		place(id, low, at(root).Mul4(yaw(a)).Mul4(uniform(s)), c)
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
			if root[1] < 1.4 {
				if j%3 == 0 {
					add(pebble, 0, root, 1.63, .17*float32(j), rgb(0x7c745f))
				} else {
					add(plants, 0, root, 2.6, .57*float32(j), rgb(0x69954d))
				}
				if j%3 != 1 || root[1] < .29 {
					continue
				}
			}
			h := r.between(8, 22) + 2*sin(.83*x+float32(math.Mod(dist, 350))*.05)
			a := r.between(0, tau)
			s := min(h*r.between(.18, .36), d+1.45)
			variant := r.IntN(len(n.branches))
			id := simple
			low := simple
			color := r.choose(0x4d8753, 0x346c44, 0x619452, 0x346947, 0x859d42, 0x5a9045, 0x367a54, 0x779742)
			isPalm := r.Float32() < .26 || root[1] < 2.7
			if isPalm {
				id, low = palmClose, palmFar
				color = r.choose(0x79973d, 0x58883d, 0x428354, 0x669756)
				s = min(d+1.5, r.between(2.65, 5.2))
			}
			if isPalm && d > 42 {
				id = low
			}
			top := root.Add(up.Mul(h * .96))
			vine, blossom := top, top
			wood := n.distantTrunk
			if isPalm {
				wood = n.palmTrunk
			}
			brightness := r.between(.63, 1.36)
			imported := n.imports != nil && !isPalm && (d < 16 && j%2 == 1 || d >= 16 && d < 40 && j%7 == 0)
			if imported {
				kind := int(a*29/tau) % len(treeNames)
				n.putTree(chunk, kind, root, side, d, h*1.12, a, brightness)
			} else if !isPalm && d < 14 {
				tree := n.branches[variant]
				m := tree.plant(chunk, &n, root, a, h, s, brightness, color)
				if d < 13 {
					vine = tree.anchor(m, side, .69*h)
					blossom = tree.anchor(m, side, .93*h)
				}
			} else {
				stem := at(root).Mul4(yaw(a)).Mul4(uniform(h))
				if isPalm {
					// Lean seaward on open ground, varying the angle by tree.
					// Apply the same transform to both trunk detail levels.
					lean := polar(a, .038+.079*abs(sin(a*5)), 0)
					if root[1] < 3 {
						lean[0] -= side * (.065 + .093*abs(cos(3*a)))
					}
					stem[4], stem[6] = h*lean[0], h*lean[2]
					top = top.Add(lean.Mul(h * .96))
				}
				place(wood, wood, stem, white.Mul(brightness))
				add(id, low, top, s, a, color)
			}
			// Decorations follow real twig junctions on procedural trees.
			// Consume the same random draws for either tree type.
			decorate := func(mesh gfx.MeshID, p v3, size float32, tint v3) {
				if !imported {
					add(mesh, 0, p, size, a, tint)
				}
			}
			if !isPalm && d < 13 {
				if r.Float32() < .5 {
					decorate(vines, vine, r.between(3.2, 8.2), r.choose(0x72a938, 0x578937))
				}
				if r.Float32() < .38 {
					decorate(flowers, blossom, min(s*.28, 1.15), r.choose(0xff5a33, 0xfe5289, 0xffbf32))
				}
			}
			if d < 10 && j%2 == 0 {
				v := root.Add(up.Mul(.56 * h))
				add(plants, 0, v, 2.15, a, r.choose(0x0f6638, 0x5b952d))
				add(vines, 0, v, r.between(1, 4), a, r.choose(0x0b613d, 0x398435))
			}
			// Shade-tolerant saplings break up gaps between the big trunks.
			if d > 4 && d < 25 && j%2 == 0 {
				add(simple, 0, root.Add(up.Mul(h*.23)), s*.72, a, v3{.035, .133, .069})
				add(plants, 0, root.Add(up.Mul(.28)), s*.79, a, v3{.046, .178, .065})
			}
			if root[1] < 3.2 {
				add(plants, 0, root, s*.82, a, v3{.08, .24, .05})
				add(simple, 0, root.Add(up.Mul(1.1)), s*.57, -a, v3{.086, .29, .047})
			}
			chunk.trees++
		}
		for range 42 {
			z := -r.between(0, strip)
			dist := start - float64(z)
			x := l.path(dist) + side*r.between(3.3, 7)
			h := chunk.height(x, -z)
			if h <= 0 {
				continue
			}
			a := r.between(0, tau)
			rise := r.between(1.6, 5.4)
			add(n.palmTrunk, 0, v3{x, h - .3, z}, rise, a, white)
			add(palmFar, 0, v3{x, h + rise*.96 - .3, z}, r.between(1.1, 3.3), a, r.choose(0x538f49, 0x196d57, 0x79a542))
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
