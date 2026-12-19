package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed terrain/12-1535-2320.png
var startTile []byte

//go:embed terrain/12-1535-2323.png
var coastTile []byte

const (
	radius                           = 6371008.8
	coastLat, coastLon, coastHeading = -23.526847930535638, -45.03386878967285, 350
	startLat                         = -23.282192225
	startLon                         = -45.043087006
	zoom                             = 12
	tiles                            = 1 << zoom
	pixels                           = tiles * 256
)

type route struct{ origin, front, right [3]float64 }

func course(lat, lon, bearing float64) route {
	p, l, h := lat*math.Pi/180, lon*math.Pi/180, bearing*math.Pi/180
	sp, cp := math.Sincos(p)
	sl, cl := math.Sincos(l)
	sh, ch := math.Sincos(h)
	north := [3]float64{-sp * cl, -sp * sl, cp}
	east := [3]float64{-sl, cl, 0}
	r := route{origin: [3]float64{cp * cl, cp * sl, sp}}
	for i := range 3 {
		r.front[i] = north[i]*ch + east[i]*sh
		r.right[i] = east[i]*ch - north[i]*sh
	}
	return r
}

// Great-circle travel in metres. Use doubles until the last camera-relative step.
func (r route) location(distance, across float64) (lat, lon float64) {
	sd, cd := math.Sincos(distance / radius)
	sx, cx := math.Sincos(across / radius)
	var p [3]float64
	for i := range 3 {
		p[i] = (r.origin[i]*cd+r.front[i]*sd)*cx + r.right[i]*sx
	}
	return math.Atan2(p[2], math.Hypot(p[0], p[1])) * 180 / math.Pi, math.Atan2(p[1], p[0]) * 180 / math.Pi
}

type tileKey struct{ x, y int }
type tile struct {
	data [256 * 256]float32
	used uint64
}
type atlas struct {
	recycled <-chan ridgeStorage
	yieldAt  time.Time
	measured bool
	ctx      context.Context
	route    route
	offline  bool
	dir      string
	cache    map[tileKey]*tile
	tick     uint64
}

func decodeTile(data []byte) (*tile, error) {
	c, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if c.Width != 256 || c.Height != 256 {
		return nil, fmt.Errorf("invalid elevation tile dimensions")
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	t := new(tile)
	for i := range t.data {
		r, g, b, _ := im.At(i%256, i/256).RGBA()
		t.data[i] = float32(int((r>>8)*256+(g>>8))-32768) + float32(b>>8)/256
	}
	return t, nil
}

var tileClient = &http.Client{Timeout: 12 * time.Second}
var errCoverage = errors.New("outside terrain coverage")

func (a *atlas) fetch(k tileKey) (*tile, error) {
	if k == (tileKey{1535, 2323}) {
		return decodeTile(coastTile)
	}
	if k == (tileKey{1535, 2320}) {
		return decodeTile(startTile)
	}
	path := filepath.Join(a.dir, k.name())
	if a.dir != "" {
		if t := a.cached(path); t != nil {
			return t, nil
		}
	}
	if a.offline {
		return nil, fmt.Errorf("%w at tile %v, restart without -offline to stream more terrain", errCoverage, k)
	}
	url := fmt.Sprintf("https://s3.amazonaws.com/elevation-tiles-prod/terrarium/%d/%d/%d.png", zoom, k.x, k.y)
	req, err := http.NewRequestWithContext(a.ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := tileClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("terrain %v: %s", k, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 1024*1024))
	if err != nil {
		return nil, err
	}
	t, err := decodeTile(data)
	if err == nil && a.dir != "" {
		if writeErr := cacheTile(path, data); writeErr != nil {
			fmt.Fprintln(os.Stderr, "Could not cache terrain.", writeErr)
		}
	}
	return t, err
}

// One terrain worker owns this cache. Discard the least recently used tile.
func (a *atlas) pixel(x, y int) (float32, error) {
	x = (x%pixels + pixels) % pixels
	y = min(pixels-1, max(0, y))
	k := tileKey{x / 256, y / 256}
	t := a.cache[k]
	if t == nil {
		var err error
		t, err = a.fetch(k)
		if err != nil {
			return 0, err
		}
		if a.cache == nil {
			a.cache = make(map[tileKey]*tile)
		}
		if len(a.cache) >= 16 {
			oldest := a.tick + 1
			var key tileKey
			for j, v := range a.cache {
				if v.used < oldest {
					key, oldest = j, v.used
				}
			}
			delete(a.cache, key)
		}
		a.cache[k] = t
	}
	a.tick++
	t.used = a.tick
	return t.data[(y%256)*256+x%256], nil
}
func (a *atlas) height(d, x float64) (float32, error) {
	lat, lon := a.route.location(d, x)
	if math.Abs(lat) > 85.05112878 {
		return 0, fmt.Errorf("%w at latitude %.5f, choose a heading away from the pole", errCoverage, lat)
	}
	u := (lon+180)/360*pixels - .5
	v := (1-math.Asinh(math.Tan(lat*math.Pi/180))/math.Pi)*pixels*.5 - .5
	i, j := int(math.Floor(u)), int(math.Floor(v))
	var h [4]float32
	for k := range 4 {
		var err error
		h[k], err = a.pixel(i+k%2, j+k/2)
		if err != nil {
			return 0, err
		}
	}
	f := float32(u - float64(i))
	return mix(mix(h[0], h[1], f), mix(h[2], h[3], f), float32(v-float64(j))), nil
}
