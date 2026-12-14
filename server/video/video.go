package video

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/sechexx/mattermost-plugin-compression/server/compress"
)

// SupportedExtension reports whether the extension (without dot, lower
// case) is a video format we can convert.
func SupportedExtension(ext string) bool {
	switch ext {
	case "mp4", "webm", "mov":
		return true
	}
	return false
}

// ffmpegCodec maps the configured video codec to an ffmpeg encoder name.
func ffmpegCodec(codec string) (string, bool) {
	switch codec {
	case "h264":
		return "libx264", true
	case "h265":
		return "libx265", true
	case "av1":
		return "libaom-av1", true
	}
	return "", false
}

// Process re-encodes (or re-compresses) the video: it scales the video
// down to MaxVideoHeight and re-encodes with the configured codec, CRF
// and audio bitrate.
//
// It returns:
//   - ok: out, outExt — the converted file (smaller than the input)
//   - skip: file should be stored unchanged (not ok, no error)
//   - timedOut: true — conversion ran past the timeout, store unchanged
//   - err: non-nil — the upload is rejected (conversion failed)
//
// A video is only replaced if the converted output is strictly smaller
// than the original.
func Process(data []byte, cfg compress.Config) (out []byte, outExt string, timedOut bool, err error) {
	if int64(len(data)) > int64(cfg.MaxVideoSizeMB)*1024*1024 {
		// Too large: store as sent.
		return nil, "", false, nil
	}

	in, err := os.CreateTemp("", "compression-video-in-*.tmp")
	if err != nil {
		return nil, "", false, err
	}
	defer os.Remove(in.Name())
	if _, err := in.Write(data); err != nil {
		in.Close()
		return nil, "", false, err
	}
	if err := in.Close(); err != nil {
		return nil, "", false, err
	}

	if cfg.VideoCodec == "av1" {
		outExt = "webm"
	}
	outDir, err := os.MkdirTemp("", "compression-video-out-")
	if err != nil {
		return nil, "", false, err
	}
	defer os.RemoveAll(outDir)
	outExt = "mp4"
	if cfg.VideoCodec == "av1" {
		outExt = "webm"
	}
	outPath := filepath.Join(outDir, "out."+outExt)

	args := []string{
		"-i", in.Name(),
		"-vf", "scale=-2:" + strconv.Itoa(cfg.MaxVideoHeight),
		"-c:v", ffmpegCodecName(cfg.VideoCodec),
	}
	if cfg.VideoCodec != "av1" {
		args = append(args, "-crf", strconv.Itoa(cfg.VideoCRF))
	}
	args = append(args, "-b:a", strconv.Itoa(cfg.AudioBitrateKbps)+"k", "-y", outPath)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.VideoTimeoutSeconds)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) {
			return nil, "", true, nil
		}
		return nil, "", false, fmt.Errorf("%w: %s", err, stderr.String())
	}

	out, err = os.ReadFile(outPath)
	if err != nil {
		return nil, "", false, err
	}
	if len(out) >= len(data) {
		// Never make the file bigger: keep the original.
		return nil, "", false, nil
	}
	if cfg.VideoCodec == "av1" {
		return out, "webm", false, nil
	}
	return out, "mp4", false, nil
}

func ffmpegCodecName(codec string) string {
	switch codec {
	case "h264":
		return "libx264"
	case "h265":
		return "libx265"
	case "av1":
		return "libaom-av1"
	}
	return "libx264"
}
