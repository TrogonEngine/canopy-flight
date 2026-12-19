package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Publish complete files so an interrupted write never replaces the last good copy.
func publish(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	out, err := os.CreateTemp(dir, ".canopy-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	_, err = out.Write(data)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(out.Name(), path)
}

func cacheDir() string {
	root, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "canopy-flight", "terrain")
}

func (a *atlas) cached(path string) *tile {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 1<<20))
	if err != nil {
		return nil
	}
	t, err := decodeTile(data)
	if err != nil {
		return nil
	}
	if !a.offline {
		now := time.Now()
		_ = os.Chtimes(path, now, now)
	}
	return t
}

const diskLimit = 128

func cacheTile(path string, data []byte) error {
	if err := publish(path, data); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) <= diskLimit {
		return nil
	}
	var files []os.FileInfo
	for _, e := range entries {
		var x, y int
		if _, err := fmt.Sscanf(e.Name(), "terrarium-12-%d-%d.png", &x, &y); err != nil || e.Name() != (tileKey{x, y}).name() {
			continue
		}
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, info)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime().Before(files[j].ModTime()) })
	for len(files) > diskLimit {
		if err := os.Remove(filepath.Join(dir, files[0].Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		files = files[1:]
	}
	return nil
}
func (k tileKey) name() string { return fmt.Sprintf("terrarium-%d-%d-%d.png", zoom, k.x, k.y) }

// The flight corridor depends on its original great circle, absolute distance
// and seed. Save those inputs instead of serializing generated meshes.
type checkpoint struct {
	Lat, Lon, Heading, Distance                  float64
	Seed                                         uint64
	Birds, Swarm                                 int
	Clock                                        float64
	Alt, Side, Camera, Speed, Bank, Climb, Angle float32
	Manual                                       bool
}

func flightPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "canopy-flight", "flight.json"), nil
}
func saveFlight(o options, f flight) error {
	path, err := flightPath()
	if err != nil {
		return err
	}
	c := checkpoint{Lat: o.lat, Lon: o.lon, Heading: o.bearing, Distance: f.distance, Seed: o.seed, Birds: o.birds, Swarm: o.swarm, Clock: f.clock, Alt: f.alt, Side: f.side, Camera: f.camera, Speed: f.speed, Bank: f.bank, Climb: f.climb, Angle: f.angle, Manual: f.manual}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return publish(path, data)
}
func (o *options) restore() error {
	path, err := flightPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("resume flight (press K during a flight to save): %w", err)
	}
	var c checkpoint
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	if c.Alt < 5 || c.Alt > 62 || abs(c.Side) > 3.1 || c.Speed < 9 || c.Speed > 18 || abs(c.Camera) > 1.05 || abs(c.Angle) > 1.05 || abs(c.Bank) > 1 || abs(c.Climb) > 1 || c.Clock < 0 || c.Clock > 1e7 {
		return fmt.Errorf("invalid saved flight")
	}
	o.lat, o.lon, o.bearing, o.seed, o.birds, o.start, o.seconds = c.Lat, c.Lon, c.Heading, c.Seed, c.Birds, c.Distance, 0
	o.swarm = c.Swarm
	o.saved = &c
	return nil
}
