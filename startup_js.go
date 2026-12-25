package main

import (
	"syscall/js"

	"github.com/trogonengine/trogon/core/contracts/gfx"
	"github.com/trogonengine/trogon/render"
)

// Keep first-use GPU compilation behind the loading image. Do not advance
// simulation time or acquire a visible canvas texture during warmup.
func (g *game) prepareBrowser(r *render.Renderer) error {
	var p gfx.FramePacket
	if err := g.v.frame(&p, g.f, uint32(g.o.w), uint32(g.o.h), gfx.TargetOffscreen); err != nil {
		return err
	}
	if err := r.PrewarmFrame(&p); err != nil {
		return err
	}
	g.v.cameraCut = true
	window := js.Global().Get("window")
	if window.Truthy() {
		window.Call("dispatchEvent", window.Get("Event").New("canopy-ready"))
	}
	return nil
}
