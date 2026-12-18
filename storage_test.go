package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestTerrainCache(t *testing.T) {
	dir := t.TempDir()
	a := atlas{dir: dir, offline: true}
	k := tileKey{1535, 2319}
	path := filepath.Join(dir, k.name())
	if err := cacheTile(path, startTile); err != nil {
		t.Fatal(err)
	}
	if _, err := a.fetch(k); err != nil {
		t.Fatal(err)
	}
	if err := publish(path, []byte("damaged PNG")); err != nil {
		t.Fatal(err)
	}
	if _, err := a.fetch(k); !errors.Is(err, errCoverage) {
		t.Fatal("used damaged terrain", err)
	}
	keep := filepath.Join(dir, "unrelated.png")
	if err := publish(keep, nil); err != nil {
		t.Fatal(err)
	}
	for i := range diskLimit {
		if err := cacheTile(filepath.Join(dir, tileKey{i, 10}.name()), nil); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != diskLimit+1 {
		t.Fatal(len(files), err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal(err)
	}
}

func TestCheckpoint(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	o := options{lat: startLat, lon: startLon, bearing: 8, birds: 27, swarm: 123456, seed: 53}
	f := initial(o)
	for range 180 {
		f.advance(1.0/60, 1, 1, true, 1000)
	}
	if err := saveFlight(o, f); err != nil {
		t.Fatal(err)
	}
	next := options{offline: true}
	if err := next.restore(); err != nil {
		t.Fatal(err)
	}
	if !next.offline || next.seed != o.seed || next.swarm != o.swarm || next.birds != o.birds || next.lat != o.lat || next.lon != o.lon || next.bearing != o.bearing || initial(next) != f {
		t.Fatal("saved position or route changed", next, initial(next), f)
	}
}
