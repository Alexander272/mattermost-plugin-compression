package compress

// Config holds the plugin settings (keys must match the plugin.json
// settings_schema).
type Config struct {
	EnableImageCompression bool `json:"EnableImageCompression"`
	MinSizeToProcessKB     int  `json:"MinSizeToProcessKB"`
	MaxEdgeLength          int  `json:"MaxEdgeLength"`
	JpegQuality            int  `json:"JpegQuality"`
	MaxConcurrentImageJobs int  `json:"MaxConcurrentImageJobs"`

	// ConvertOpaquePNGToJPEG converts PNG files without an alpha
	// channel to JPEG (extension becomes .jpg). Default false.
	ConvertOpaquePNGToJPEG bool `json:"ConvertOpaquePNGToJPEG"`
	// ExcludedChannelIDs is a comma-separated list of channel IDs
	// whose uploads are skipped entirely.
	ExcludedChannelIDs string `json:"ExcludedChannelIDs"`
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
