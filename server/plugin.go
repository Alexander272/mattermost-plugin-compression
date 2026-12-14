package main

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/sechexx/mattermost-plugin-compression/server/compress"
	"github.com/sechexx/mattermost-plugin-compression/server/video"
)

const (
	// processingTimeout bounds the compression work for a single file.
	// Images compress in ~100-400 ms normally; the bound only guards
	// pathological cases (e.g. a HEIC that is slow to decode via WASM).
	processingTimeout = 5 * time.Second

	// maxUploadBytes caps how much of an uploaded file is read.
	maxUploadBytes = 100 << 20 // 100 MB

)

// Concurrency limiting for compress.Process runs. Each HEIC decode
// spins up a WASM engine that is memory/CPU hungry, so without a bound
// many simultaneous uploads (e.g. 30 heavy HEIC files) can exhaust
// the container.
var (
	concurrencyRunning int64
	concurrencyLimit   int64 = 4
)

// ffmpegAvailable reports (cached) whether the ffmpeg binary is on PATH.
var (
	ffmpegOnce    sync.Once
	ffmpegPresent bool
)

func ffmpegAvailable() bool {
	ffmpegOnce.Do(func() {
		_, err := exec.LookPath("ffmpeg")
		ffmpegPresent = err == nil
	})
	return ffmpegPresent
}

func tryAcquireSlot() bool {
	for {
		cur := atomic.LoadInt64(&concurrencyRunning)
		if cur >= concurrencyLimit {
			return false
		}
		if atomic.CompareAndSwapInt64(&concurrencyRunning, cur, cur+1) {
			return true
		}
	}
}

func releaseSlot() {
	atomic.AddInt64(&concurrencyRunning, -1)
}

// Plugin is the compression plugin. It implements the hooks it needs;
// all other hooks fall back to the defaults provided by the embedded
// plugin.MattermostPlugin.
type Plugin struct {
	plugin.MattermostPlugin

	settings       compress.Config
	settingsLoaded bool
}

// OnActivate loads the plugin configuration and registers the
// /compression-stats command.
func (p *Plugin) OnActivate() error {
	if err := p.loadSettings(); err != nil {
		return err
	}
	if p.API == nil {
		return nil
	}
	return p.API.RegisterCommand(&model.Command{
		Trigger:      "compression-stats",
		DisplayName:  currentMessages().commandDisplayName,
		AutoComplete: false,
	})
}

// OnDeactivate does nothing.
func (p *Plugin) OnDeactivate() error {
	return nil
}

// OnConfigurationChange reloads the plugin configuration.
func (p *Plugin) OnConfigurationChange() error {
	if p.API == nil {
		return nil
	}
	return p.loadSettings()
}

func (p *Plugin) loadSettings() error {
	if p.API == nil {
		return nil
	}
	if err := p.API.LoadPluginConfiguration(&p.settings); err != nil {
		return err
	}
	p.settingsLoaded = true
	return nil
}

// effectiveConfig returns the settings, loading them from the plugin
// configuration when possible. Values are normalized to the supported
// ranges; invalid values are replaced by the defaults and a warning
// naming the setting goes to the server log.
func (p *Plugin) effectiveConfig() compress.Config {
	if !p.settingsLoaded {
		cfg := compress.DefaultConfig()
		if p.API != nil {
			if err := p.API.LoadPluginConfiguration(&cfg); err != nil {
				return compress.DefaultConfig()
			}
		}
		cfg = compress.NormalizeConfig(cfg)
		p.settings = cfg
		p.settingsLoaded = true
	}
	cfg := compress.NormalizeConfig(p.settings)
	p.warnConfigValues(cfg)
	return cfg
}

// warnConfigValues logs which settings had to be replaced by defaults.
func (p *Plugin) warnConfigValues(cfg compress.Config) {
	def := compress.DefaultConfig()
	if cfg.MaxEdgeLength != def.MaxEdgeLength {
		p.apiLogDebug(fmt.Sprintf("Invalid MaxEdgeLength, using default %d", def.MaxEdgeLength))
	}
	if cfg.JpegQuality != def.JpegQuality {
		p.apiLogDebug(fmt.Sprintf("Invalid JpegQuality, using default %d", def.JpegQuality))
	}
	if cfg.MinSizeToProcessKB != def.MinSizeToProcessKB {
		p.apiLogDebug(fmt.Sprintf("Invalid MinSizeToProcessKB, using default %d", def.MinSizeToProcessKB))
	}
	if cfg.MaxConcurrentImageJobs != def.MaxConcurrentImageJobs {
		p.apiLogDebug(fmt.Sprintf("Invalid MaxConcurrentImageJobs, using default %d", def.MaxConcurrentImageJobs))
	}
}

func (p *Plugin) apiLogDebug(msg string) {
	if p.API == nil {
		return
	}
	p.API.LogDebug(msg)
}

// excludedChannelSet parses the comma-separated ExcludedChannelIDs list.
func excludedChannelSet(cfg compress.Config) map[string]bool {
	set := map[string]bool{}
	for _, id := range strings.Split(cfg.ExcludedChannelIDs, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			set[id] = true
		}
	}
	return set
}

// FileWillBeUploaded is invoked when a file is uploaded, but before it is
// committed to backing store. Supported images (JPEG, PNG, HEIC, HEIF) are
// decoded (with EXIF orientation applied), optionally scaled to MaxEdge and
// re-encoded (HEIC/HEIF become JPEG). If the result would not be smaller
// than the original, or the file is not supported, the original is kept.
func (p *Plugin) FileWillBeUploaded(c *plugin.Context, info *model.FileInfo, file io.Reader, output io.Writer) (*model.FileInfo, string) {
	data, ok := readUpload(file)
	if !ok {
		return nil, ""
	}

	cfg := p.effectiveConfig()

	if excluded := excludedChannelSet(cfg); excluded[info.ChannelId] {
		return nil, ""
	}

	ext := fileExtension(info.Name)
	isImage := compress.SupportedExtension(ext)
	isVideo := video.SupportedExtension(ext)
	if !isImage && !isVideo {
		return nil, ""
	}

	if isImage {
		if !cfg.EnableImageCompression {
			return nil, ""
		}
		if int64(len(data)) < int64(cfg.MinSizeToProcessKB)*1024 {
			return nil, ""
		}
	} else {
		if !cfg.EnableVideoCompression {
			return nil, ""
		}
		if !ffmpegAvailable() {
			// Without ffmpeg, videos are stored as sent.
			return nil, ""
		}
	}

	// Limit concurrency: if all slots are busy, keep the original.
	if isVideo {
		concurrencyLimit = int64(cfg.MaxConcurrentVideoJobs)
	} else {
		concurrencyLimit = int64(cfg.MaxConcurrentImageJobs)
	}
	if !tryAcquireSlot() {
		return nil, ""
	}
	defer releaseSlot()

	// Video conversions use their own, longer deadline.
	deadline := processingTimeout
	if isVideo && cfg.VideoTimeoutSeconds > 0 {
		deadline = time.Duration(cfg.VideoTimeoutSeconds) * time.Second
	}

	type outcome struct {
		data     []byte
		ext      string
		modified bool
		reject   string
	}
	done := make(chan outcome, 1)
	go func() {
		if isVideo {
			out, outExt, _, err := video.Process(data, cfg)
			if err != nil {
				done <- outcome{reject: err.Error()}
				return
			}
			if out == nil {
				done <- outcome{}
				return
			}
			done <- outcome{data: out, ext: outExt, modified: true}
			return
		}
		out, outExt, ok := compress.Process(data, ext, cfg)
		if !ok {
			done <- outcome{}
			return
		}
		done <- outcome{data: out, ext: outExt, modified: true}
	}()

	select {
	case o := <-done:
		if o.reject != "" {
			return nil, o.reject
		}
		if !o.modified {
			return nil, ""
		}
		if _, err := output.Write(o.data); err != nil {
			return nil, ""
		}
		newInfo := *info
		newInfo.Name = replaceExtension(info.Name, o.ext)
		newInfo.Extension = o.ext
		newInfo.MimeType = mime.TypeByExtension("." + o.ext)
		p.logCompression(info.Name, len(data), len(o.data))
		p.recordCompression(int64(len(data)), int64(len(o.data)))
		return &newInfo, ""
	case <-time.After(deadline):
		// Timed out: keep the original file untouched.
		return nil, ""
	}
}

// readUpload reads the whole uploaded file, capped at maxUploadBytes.
func readUpload(file io.Reader) ([]byte, bool) {
	data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		return nil, false
	}
	if int64(len(data)) > maxUploadBytes {
		return nil, false
	}
	return data, true
}

func fileExtension(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
}

func replaceExtension(name, newExt string) string {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	return base + "." + newExt
}

// logCompression logs how much space a file was saved.
func (p *Plugin) logCompression(name string, originalSize, compressedSize int) {
	if p.API == nil {
		return
	}
	saved := originalSize - compressedSize
	percent := 0
	if originalSize > 0 {
		percent = saved * 100 / originalSize
	}
	p.API.LogDebug(fmt.Sprintf("compression: %s: %d -> %d bytes (saved %d%%)", name, originalSize, compressedSize, percent))
}

const compressionStatsKey = "compression-stats"

type compressionStats struct {
	Compressed int64 `json:"compressed"`
	SavedBytes int64 `json:"saved_bytes"`
}

// recordCompression updates the persistent compression statistics.
func (p *Plugin) recordCompression(originalSize, compressedSize int64) {
	s := compressionStats{}
	if p.API != nil {
		if data, appErr := p.API.KVGet(compressionStatsKey); appErr == nil && len(data) > 0 {
			_ = json.Unmarshal(data, &s)
		}
	}
	s.Compressed++
	s.SavedBytes += originalSize - compressedSize
	if p.API != nil {
		if data, err := json.Marshal(s); err == nil {
			p.API.KVSet(compressionStatsKey, data)
		}
	}
}

// statsSummary returns a human-readable summary of the stats in the
// given language.
func (p *Plugin) statsSummary(m messages) string {
	s := compressionStats{}
	if p.API != nil {
		if data, appErr := p.API.KVGet(compressionStatsKey); appErr == nil && len(data) > 0 {
			_ = json.Unmarshal(data, &s)
		}
	}
	return m.statsSummary(s.Compressed, s.SavedBytes)
}

// ExecuteCommand handles plugin slash commands.
func (p *Plugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	switch args.Command {
	case "compression-stats":
		return &model.CommandResponse{
			ResponseType: "text",
			Text:         p.statsSummary(p.messagesForUser(args.UserId)),
			Username:     "compression",
		}, nil
	}
	return nil, nil
}
