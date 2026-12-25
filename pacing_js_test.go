package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/trogonengine/trogon/render"
)

func TestBrowserQualityPacing(t *testing.T) {
	cfg := (options{aa: "taa", upscale: "fsr1"}).rendererConfig()
	if !cfg.DisableRayTracing || cfg.AntiAliasing != render.AATemporal || cfg.Upscaler != "fsr1" || cfg.ShadowSize != 1536 || !cfg.TemporalAtmosphere {
		t.Fatal("unexpected browser quality settings")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := atlas{ctx: ctx, yieldAt: time.Now().Add(-time.Second)}
	if err := a.yieldTerrain(); !errors.Is(err, context.Canceled) {
		t.Fatalf("terrain worker ignored cancellation: %v", err)
	}
}
