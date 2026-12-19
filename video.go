package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// Send completed frames directly to the encoder. The pipe applies back
// pressure, so memory use is independent of the flight's duration.
type videoWriter struct {
	cmd   *exec.Cmd
	input io.WriteCloser
}

func startVideo(o options) (*videoWriter, error) {
	path, err := filepath.Abs(o.video)
	if err != nil {
		return nil, err
	}
	// Some FFmpeg builds exit successfully on an existing file when
	// the input pipe closes. Give the caller an unambiguous error up front.
	// Keep -n as a second check in case the path appears after this point.
	if _, err := os.Lstat(path); err == nil {
		return nil, &os.PathError{Op: "create", Path: path, Err: os.ErrExist}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	cmd := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-n",
		"-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", o.w, o.h),
		"-framerate", strconv.Itoa(o.fps), "-i", "pipe:0",
		"-c:v", "libx264", "-preset", "fast", "-crf", "17", "-pix_fmt", "yuv420p",
		"-movflags", "+faststart", "-f", "mp4", path)
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		input.Close()
		return nil, fmt.Errorf("video requires FFmpeg with libx264: %w", err)
	}
	return &videoWriter{cmd, input}, nil
}

func (v *videoWriter) close() error {
	err := v.input.Close()
	if waitErr := v.cmd.Wait(); waitErr != nil {
		return fmt.Errorf("encoding video: %w", waitErr)
	}
	return err
}
