package main

import (
	"bytes"
	"math"
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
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
	near, far := palm(rng(7), true), palm(rng(7), false)
	if len(far.Indices) >= len(near.Indices) {
		t.Fatal("missing cheaper palm crown")
	}
	for _, g := range []*geometry{near, far, trunk(rng(7), true), trunk(rng(7), false), simpleCrown(rng(7))} {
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

// A leaf tilts in both directions across its midrib. Uncovered texels
// must not contribute a diagonal slope when filtered at cutout edges.
func TestPackedLeafRelief(t *testing.T) {
	for _, palm := range []bool{false, true} {
		tex := foliageMap(palm)
		if tex.Format != gfx.FormatRGBA8Unorm {
			t.Fatal("sRGB would distort leaf slopes")
		}
		for level, px := range tex.Mips {
			lo, hi := [2]byte{255, 255}, [2]byte{}
			for i := 0; i < len(px); i += 4 {
				if px[i+3] == 0 {
					if px[i] != 128 || px[i+1] != 128 {
						t.Fatal("non-neutral edge", level)
					}
					continue
				}
				for k := range 2 {
					lo[k] = min(lo[k], px[i+k])
					hi[k] = max(hi[k], px[i+k])
				}
			}
			if level == 0 && (lo[0] > 90 || lo[1] > 90 || hi[0] < 166 || hi[1] < 166) {
				t.Fatal("missing folds", lo, hi)
			}
		}
	}
	for _, m := range []*geometry{simpleCrown(rng(5)), fern(rng(5)), palm(rng(5), false)} {
		for j := 0; j < len(m.Vertices); j += 12 {
			v := m.Vertices[j:][:12]
			n, tangent := v3(v[3:6]), v3(v[8:11])
			if !(abs(tangent.Len()-1) < .001 && abs(tangent.Dot(n)) < .001 && v[11] > 0) {
				t.Fatal("invalid tangent or pigment", m.Label, v)
			}
		}
	}
}
