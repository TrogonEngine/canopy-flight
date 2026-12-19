//go:build !js

package main

import "github.com/trogonengine/render"

func (*game) prepareBrowser(*render.Renderer) error { return nil }
