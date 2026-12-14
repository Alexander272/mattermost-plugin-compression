package compress

// Config holds the plugin settings (keys must match the plugin.json
// settings_schema).
type Config struct {
	EnableImageCompression bool `json:"EnableImageCompression"`
	MinSizeToProcessKB     int  `json:"MinSizeToProcessKB"`
	MaxEdgeLength          int  `json:"MaxEdgeLength"`
	JpegQuality            int  `json:"JpegQuality"`
	MaxConcurrentImageJobs int  `json:"MaxConcurrentImageJobs"`

	ConvertOpaquePNGToJPEG bool   `json:"ConvertOpaquePNGToJPEG"`
	ExcludedChannelIDs     string `json:"ExcludedChannelIDs"`

	EnableVideoCompression bool   `json:"EnableVideoCompression"`
	MaxVideoHeight         int    `json:"MaxVideoHeight"`
	VideoCodec             string `json:"VideoCodec"`
	VideoCRF               int    `json:"VideoCRF"`
	AudioBitrateKbps       int    `json:"AudioBitrateKbps"`
	VideoTimeoutSeconds    int    `json:"VideoTimeoutSeconds"`
	MaxVideoSizeMB         int    `json:"MaxVideoSizeMB"`
	MaxConcurrentVideoJobs int    `json:"MaxConcurrentVideoJobs"`
}

// DefaultConfig returns the default settings.
func DefaultConfig() Config {
	return Config{
		EnableImageCompression: true,
		MinSizeToProcessKB:     512,
		MaxEdgeLength:          2560,
		JpegQuality:            85,
		MaxConcurrentImageJobs: 4,

		ConvertOpaquePNGToJPEG: false,
		ExcludedChannelIDs:     "",

		EnableVideoCompression: true,
		MaxVideoHeight:         1080,
		VideoCodec:             "h264",
		VideoCRF:               23,
		AudioBitrateKbps:       128,
		VideoTimeoutSeconds:    240,
		MaxVideoSizeMB:         2048,
		MaxConcurrentVideoJobs: 1,
	}
}

// NormalizeConfig clamps the values to the supported ranges. Invalid
// values are replaced by the defaults, matching the plugin settings
// contract ("An invalid value is ignored, the standard value is
// used, and a warning naming the setting goes to the server log").
func NormalizeConfig(cfg Config) Config {
	if cfg.MaxEdgeLength < 100 || cfg.MaxEdgeLength > 10000 {
		cfg.MaxEdgeLength = DefaultConfig().MaxEdgeLength
	}
	if cfg.JpegQuality < 1 || cfg.JpegQuality > 100 {
		cfg.JpegQuality = DefaultConfig().JpegQuality
	}
	if cfg.MinSizeToProcessKB < 0 || cfg.MinSizeToProcessKB > 100000 {
		cfg.MinSizeToProcessKB = DefaultConfig().MinSizeToProcessKB
	}
	if cfg.MaxConcurrentImageJobs < 1 || cfg.MaxConcurrentImageJobs > 256 {
		cfg.MaxConcurrentImageJobs = DefaultConfig().MaxConcurrentImageJobs
	}
	if cfg.MaxVideoHeight < 240 || cfg.MaxVideoHeight > 4320 {
		cfg.MaxVideoHeight = DefaultConfig().MaxVideoHeight
	}
	switch cfg.VideoCodec {
	case "h264", "h265", "av1":
	default:
		cfg.VideoCodec = DefaultConfig().VideoCodec
	}
	if cfg.VideoCRF < 0 || cfg.VideoCRF > 51 {
		cfg.VideoCRF = DefaultConfig().VideoCRF
	}
	if cfg.AudioBitrateKbps < 8 || cfg.AudioBitrateKbps > 512 {
		cfg.AudioBitrateKbps = DefaultConfig().AudioBitrateKbps
	}
	if cfg.VideoTimeoutSeconds < 10 || cfg.VideoTimeoutSeconds > 86400 {
		cfg.VideoTimeoutSeconds = DefaultConfig().VideoTimeoutSeconds
	}
	if cfg.MaxVideoSizeMB < 1 || cfg.MaxVideoSizeMB > 100000 {
		cfg.MaxVideoSizeMB = DefaultConfig().MaxVideoSizeMB
	}
	if cfg.MaxConcurrentVideoJobs < 1 || cfg.MaxConcurrentVideoJobs > 64 {
		cfg.MaxConcurrentVideoJobs = DefaultConfig().MaxConcurrentVideoJobs
	}
	return cfg
}

// SupportedExtension reports whether the extension (without dot, lower
// case) is a supported input format.
func SupportedExtension(ext string) bool {
	switch ext {
	case "jpg", "jpeg", "png", "heic", "heif":
		return true
	}
	return false
}
