package main

import (
	"bytes"
	"image"
	"image/png"
	"math/rand"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/sechexx/mattermost-plugin-compression/server/compress"
)

func noisyPNGBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rnd := rand.New(rand.NewSource(1))
	for i := range img.Pix {
		img.Pix[i] = byte(rnd.Intn(256))
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFileWillBeUploadedRecompressesPNG(t *testing.T) {
	data := noisyPNGBytes(t, 3000, 2000)
	if len(data) < 512*1024 {
		t.Fatalf("test image too small: %d bytes", len(data))
	}

	p := &Plugin{}
	info := &model.FileInfo{Name: "photo.png"}
	var out bytes.Buffer
	newInfo, replacement := p.FileWillBeUploaded(nil, info, bytes.NewReader(data), &out)

	if replacement != "" {
		t.Errorf("expected no replacement, got %q", replacement)
	}
	if newInfo == nil {
		t.Fatal("expected modified file info")
	}
	if newInfo.Name != "photo.png" {
		t.Errorf("unexpected new name %q", newInfo.Name)
	}
	if newInfo.Extension != "png" {
		t.Errorf("unexpected new extension %q", newInfo.Extension)
	}
	if newInfo.MimeType != "image/png" {
		t.Errorf("unexpected mime type %q", newInfo.MimeType)
	}
	if out.Len() >= len(data) {
		t.Errorf("expected smaller output: in=%d out=%d", len(data), out.Len())
	}
}

func TestFileWillBeUploadedSkipsSmallFile(t *testing.T) {
	data := []byte("tiny")
	p := &Plugin{}
	info := &model.FileInfo{Name: "small.png"}
	var out bytes.Buffer
	newInfo, replacement := p.FileWillBeUploaded(nil, info, bytes.NewReader(data), &out)
	if newInfo != nil || replacement != "" {
		t.Errorf("expected file to be skipped, got info=%v replacement=%q", newInfo, replacement)
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %d bytes", out.Len())
	}
}

func TestFileWillBeUploadedSkipsExcludedChannel(t *testing.T) {
	p := &Plugin{}
	p.settings = compress.Config{EnableImageCompression: true, MinSizeToProcessKB: 0, ExcludedChannelIDs: "chan1, chan2"}
	p.settingsLoaded = true
	info := &model.FileInfo{Name: "photo.png", ChannelId: "chan1"}
	var out bytes.Buffer
	newInfo, replacement := p.FileWillBeUploaded(nil, info, bytes.NewReader([]byte("data")), &out)
	if newInfo != nil || replacement != "" {
		t.Errorf("expected file to be skipped, got info=%v replacement=%q", newInfo, replacement)
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %d bytes", out.Len())
	}
}

func TestFileWillBeUploadedSkipsVideoWhenDisabled(t *testing.T) {
	p := &Plugin{}
	p.settings = compress.Config{EnableImageCompression: false, EnableVideoCompression: false}
	p.settingsLoaded = true
	info := &model.FileInfo{Name: "clip.mp4"}
	var out bytes.Buffer
	newInfo, replacement := p.FileWillBeUploaded(nil, info, bytes.NewReader([]byte("fakevideo")), &out)
	if newInfo != nil || replacement != "" {
		t.Errorf("expected file to be skipped, got info=%v replacement=%q", newInfo, replacement)
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %d bytes", out.Len())
	}
}
