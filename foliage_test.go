package main

import (
	"bytes"
	"math"
	"testing"

	"github.com/trogonengine/core/contracts/gfx"
)

func TestFoliageMips(t *testing.T) {
	for _, palm := range []bool{false, true} {
		tex := foliageMap(palm)
		if len(tex.Mips) != int(gfx.MipCount(tex.Width, tex.Height)) {
			t.Fatal("incomplete mip chain")
		}
		if !bytes.Equal(tex.Mips[0], foliageMap(palm).Mips[0]) {
			t.Fatal("unstable leaf shapes")
		}
		var coverage float64
		for i, pix := range tex.Mips {
			size := texels >> i
			if len(pix) != size*size*4 {
				t.Fatal("invalid mip size", i)
			}
			var alpha int
			for j := 3; j < len(pix); j += 4 {
				alpha += int(pix[j])
			}
			f := float64(alpha) / float64(255*size*size)
			if i == 0 {
				if f <= .15 || f >= .9 {
					t.Fatalf("invalid cutout coverage %.3f", f)
				}
				coverage = f
			}
			if math.Abs(f-coverage) > .012 {
				t.Fatalf("coverage shifted at level %d to %.3f from %.3f", i, f, coverage)
			}
		}
	}
}

func TestCanopyGeometry(t *testing.T) {
	for _, shape := range []func(random, bool) *geometry{palm, crown,
		func(r random, detail bool) *geometry { return trunk(r, false, detail) },
		func(r random, detail bool) *geometry { return trunk(r, true, detail) },
	} {
		near, far := shape(rng(7), true), shape(rng(7), false)
		if len(far.Indices) >= len(near.Indices) {
			t.Fatal("missing cheaper distant mesh", near.Label)
		}
		for _, g := range []*geometry{near, far} {
			for _, i := range g.Indices {
				if int(i) >= len(g.Vertices)/12 {
					t.Fatal("index outside mesh", g.Label, i)
				}
			}
			for j := 0; j < len(g.Vertices); j += 12 {
				a := g.Vertices[j : j+12]
				n := v3{a[3], a[4], a[5]}
				if !(abs(n.Len()-1) < .001) {
					t.Fatal("invalid surface normal", g.Label, n)
				}
				if a[6] >= 0 && (a[6] > 1 || a[7] < 0 || a[7] > 1) {
					t.Fatal("invalid leaf UV", g.Label)
				}
			}
		}
	}
}
