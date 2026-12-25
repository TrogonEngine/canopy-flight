package main

import (
	"testing"

	"github.com/trogonengine/trogon/core/contracts/gfx"
)

func TestFlightLens(t *testing.T) {
	v := view{}
	f := flight{distance: 8e9 + .25}
	l := v.flightLens(f, 720, 3.2)
	if l.Origin[2] != -f.distance || l.MotionBlur <= 0 || l.MotionStart <= 4.2 || l.FocusDistance != 3.2 {
		t.Fatal("lost flight origin or subject protection", l)
	}
	f.paused = true
	paused := v.flightLens(f, 720, 3.2)
	if paused.MotionBlur != 0 || paused.DefocusPixels != l.DefocusPixels || paused.Vignette != l.Vignette {
		t.Fatal("pause must only stop motion", paused)
	}
	f.paused = false
	v.noMotion, v.noGrade, v.noDOF = true, true, true
	if got := v.flightLens(f, 720, 3.2); got != (gfx.Lens{Origin: l.Origin}) {
		t.Fatal("disabled lens must retain only the floating origin", got)
	}
}

func TestCameraCutLastsOneFrame(t *testing.T) {
	v := view{cameraCut: true}
	if !v.flightLens(flight{}, 720, 3).Cut || v.flightLens(flight{}, 720, 3).Cut {
		t.Fatal("a camera jump should clear history for just the first frame")
	}
}
