package main

import "testing"

func TestBrowserFlightSample(t *testing.T) {
	f := initial(options{})
	start := f
	c := controls{turn: 1, climb: 1, boost: true}
	half := f.sample(1.0/120, c, 100)
	full := f.sample(1.0/60, c, 100)
	if !(f.distance < half.distance && half.distance < full.distance && half.bank > 0 && half.alt > f.alt && half.speed > f.speed) {
		t.Fatalf("unexpected intermediate pose %+v between %+v and %+v", half, f, full)
	}
	if f != start || f.sample(0, c, 100) != start {
		t.Fatal("sampling changed the tick state")
	}
	start.advance(1.0/60, 1, 1, true, 100)
	if full != start {
		t.Fatal("sample disagrees with next tick")
	}
	if f.sample(1.0/120, c, .01).distance != .01 {
		t.Fatal("exceeded streamed terrain")
	}
	f.paused = true
	if f.sample(1.0/120, c, 100) != f {
		t.Fatal("paused pose moved")
	}
}
