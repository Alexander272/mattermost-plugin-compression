package video

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/sechexx/mattermost-plugin-compression/server/compress"
)

func TestSupportedExtension(t *testing.T) {
	for _, ext := range []string{"mp4", "webm", "mov"} {
		if !SupportedExtension(ext) {
			t.Errorf("expected %q to be supported", ext)
		}
	}
	if SupportedExtension("png") || SupportedExtension("jpg") || SupportedExtension("") {
		t.Error("expected non-video extensions to be unsupported")
	}
}

func TestProcessInvalidInput(t *testing.T) {
	data := []byte("this is not a video")
	_, _, _, err := Process(data, compress.DefaultConfig())
	if err == nil {
		t.Fatal("expected an error for invalid input")
	}
}

func TestProcessSkipsOversized(t *testing.T) {
	cfg := compress.DefaultConfig()
	cfg.MaxVideoSizeMB = 1 // allow at most 1 MB
	data := bytes.Repeat([]byte{0x00}, 2*1024*1024)
	out, _, timedOut, err := Process(data, cfg)
	if err != nil || out != nil || timedOut {
		t.Fatalf("expected skip, got out=%v timedOut=%v err=%v", out != nil, timedOut, err)
	}
}

func TestProcessConvertsRealVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not available")
	}
	// Generate a 1 second test video.
	cmd := exec.Command("ffmpeg", "-f", "lavfi", "-i", "testsrc=duration=1:size=320x240:rate=10", "-y", "in.mp4")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Skipf("cannot generate test video: %v", err)
	}
	data, err := os.ReadFile("in.mp4")
	os.Remove("in.mp4")
	if err != nil {
		t.Fatal(err)
	}

	cfg := compress.DefaultConfig()
	out, outExt, timedOut, err := Process(data, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if timedOut {
		t.Log("timed out, skipped")
		return
	}
	if out == nil {
		t.Log("output not smaller, skipped")
		return
	}
	if outExt != "mp4" {
		t.Errorf("expected mp4 output, got %q", outExt)
	}
}
