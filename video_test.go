package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestVideoPipe(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("FFmpeg unavailable")
	}
	if encoders, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").Output(); err != nil || !bytes.Contains(encoders, []byte(" libx264 ")) {
		t.Skip("libx264 unavailable")
	}
	path := filepath.Join(t.TempDir(), "sky flock.mp4")
	o := options{w: 64, h: 36, fps: 30, video: path}
	v, err := startVideo(o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.input.Write(make([]byte, o.w*o.h*4*3)); err != nil {
		v.close()
		t.Fatal(err)
	}
	if err := v.close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(original, []byte("ftyp")) || !bytes.Contains(original, []byte("moov")) {
		t.Fatal("MP4 incomplete", err)
	}
	if v, err := startVideo(o); !os.IsExist(err) {
		if v != nil {
			v.close()
		}
		t.Fatalf("expected existing file error, got %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, original) {
		t.Fatal("overwrote video", err)
	}
}
