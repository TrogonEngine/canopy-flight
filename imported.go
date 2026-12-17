package main

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"math"

	"github.com/trogonengine/core/contracts/gfx"
)

//go:embed trees/*.mesh trees/*.jpg trees/*.png
var treeFiles embed.FS

var treeNames = [...]string{"island_tree_01", "island_tree_02", "island_tree_03", "tree_small_02"}

type forestTree struct {
	trunk, crown, far gfx.MeshID
	bark, leaves      gfx.MaterialID
}

// The offline bake stores indexed wood followed by four vertices per
// foliage patch. The last three patches represent the entire tree.
func decodeTree(name string, data []byte) (wood, crown, far *geometry, err error) {
	fail := func() (*geometry, *geometry, *geometry, error) {
		return nil, nil, nil, fmt.Errorf("invalid baked tree %s", name)
	}
	if len(data) < 12 {
		return fail()
	}
	order := binary.LittleEndian
	n, i, c := int(order.Uint32(data)), int(order.Uint32(data[4:])), int(order.Uint32(data[8:]))
	data = data[12:]
	if n <= 0 || n > 65535 || i <= 0 || i > 9000 || i%3 != 0 || c <= 12 || c > 1024 || c%4 != 0 || len(data) != 32*(n+c)+2*i {
		return fail()
	}
	wood, crown, far = shape(name+" bark", leaf), shape(name+" leaves", leaf), shape(name+" distant", leaf)
	points := func(g *geometry, count int) {
		g.Vertices = make([]float32, count*12)
		for j := range count {
			v := g.Vertices[j*12:][:12]
			for k := range 8 {
				v[k] = math.Float32frombits(order.Uint32(data))
				data = data[4:]
			}
			// The PBR trunk uses a tangent. Foliage uses a tint with a
			// height gradient to shade the lower layers of the canopy.
			v[8], v[11] = 1, 1
			if g != wood {
				shade := .68 + .55*v[1]
				v[8], v[9], v[10] = shade, shade, shade
			}
		}
	}
	points(wood, n)
	wood.Indices = make([]uint32, i)
	for j := range wood.Indices {
		index := int(order.Uint16(data))
		data = data[2:]
		if index >= n {
			return fail()
		}
		wood.Indices[j] = uint32(index)
	}
	for _, g := range []*geometry{crown, far} {
		count := c - 12
		if g == far {
			count = 12
		}
		points(g, count)
		for k := uint32(0); k < uint32(count); k += 4 {
			g.Indices = append(g.Indices, k, k+1, k+2, k+1, k+3, k+2, k+2, k+1, k, k+2, k+3, k+1)
		}
	}
	return wood, crown, far, nil
}

func treeTexture(path string) (*gfx.TextureData, error) {
	b, err := treeFiles.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if img.Bounds() != image.Rect(0, 0, 1024, 1024) {
		return nil, fmt.Errorf("unexpected tree texture size %s", path)
	}
	pix, ok := img.(*image.NRGBA)
	if !ok {
		pix = image.NewNRGBA(img.Bounds())
		draw.Draw(pix, pix.Bounds(), img, image.Point{}, draw.Src)
	}
	return treeMips(path, 1024, pix.Pix), nil
}

func (v *view) loadTrees() (*[4]forestTree, error) {
	var trees [4]forestTree
	for i, name := range treeNames {
		base := "trees/" + name
		b, err := treeFiles.ReadFile(base + ".mesh")
		if err != nil {
			return nil, err
		}
		wood, crown, far, err := decodeTree(name, b)
		if err != nil {
			return nil, err
		}
		tex, err := treeTexture(base + ".jpg")
		if err != nil {
			return nil, err
		}
		id, err := v.r.UploadTexture(tex)
		if err != nil {
			return nil, err
		}
		bark, err := v.r.CreateMaterial(&gfx.MaterialDesc{Label: name + " bark", Wind: gfx.WindBend{Bend: .46},
			Textures: gfx.MaterialTextures{BaseColor: id}, Params: gfx.MaterialParams{BaseColor: white.Vec4(1), Roughness: .91}})
		if err != nil {
			return nil, err
		}
		atlas, err := treeTexture(base + ".png")
		if err != nil {
			return nil, err
		}
		// Below 128 pixels the mips start mixing adjacent atlas tiles.
		atlas.Mips = atlas.Mips[:4]
		leaves := v.maskedLeaves(atlas, gfx.WindBend{Bend: .46, Flutter: .10}, false)
		trees[i] = forestTree{v.upload(wood), v.upload(crown), v.upload(far), bark, leaves}
		if v.err != nil {
			return nil, v.err
		}
	}
	return &trees, nil
}

// Separate seed and placements keep the procedural forest identical with
// the extra trees disabled. The worker only copies reusable resource IDs.
func (n nursery) plantTrees(g *grove, l valley) {
	r := rng(l.seed ^ 0x3af1c5a328 ^ uint64(g.number)*0xd1342543de82ef95)
	for _, side := range []float32{-1, 1} {
		for j := range 12 {
			z := (float32(j) + r.between(.1, .9)) * strip / 12
			dist := float64(g.number*strip) + float64(z)
			kind := r.IntN(len(treeNames))
			d := r.between(1.2, 9.3)
			x := l.path(dist) + side*(l.width(dist)+d)
			y := g.height(x, z)
			if y < 1.2 {
				continue
			}
			h := r.between(12, 26)
			a := r.between(0, tau)
			n.putTree(g, kind, v3{x, y - .35, -z}, side, d, h, a, r.between(.8, 1.22))
			g.trees++
		}
	}
}

func (n nursery) putTree(g *grove, kind int, root v3, side, gap, h, angle, light float32) {
	tree := n.imports[kind]
	// Keep asymmetric branches clear of the flight corridor while
	// varying the direction of each leaning trunk.
	a := (angle/tau - .5) * 2.72
	if side < 0 {
		a += tau * .5
	}
	if kind != 2 {
		a += tau * .25
	}
	if kind == 2 {
		h *= .8
	}
	h = min(h, (gap+3.3)*2.52)
	root[1] -= .018 * h
	m := at(root).Mul4(yaw(a)).Mul4(uniform(h))
	palette := [4]v3{{.73, 1.62, 2.10}, {.51, 1.45, 2.84}, {1.04, 1.89, 1.46}, {.61, 1.2, 1.06}}
	color := palette[kind].Mul(light)
	obj := gfx.Instance{Transform: m, Mesh: tree.trunk, Material: tree.bark, Color: white.Mul(light).Vec4(1)}
	g.near = append(g.near, obj)
	obj.Mesh, obj.Material, obj.Color = tree.crown, tree.leaves, color.Vec4(1)
	g.near = append(g.near, obj)
	obj.Mesh = tree.far
	g.far = append(g.far, obj)
	if n.groupDistant {
		g.grouped = append(g.grouped, obj)
	}
}
