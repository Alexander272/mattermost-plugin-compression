package compress

// Config holds the plugin settings (keys must match the plugin.json
// settings_schema).
type Config struct {
	Enabled       bool `json:"EnableCompression"`
	MinFileSizeKB int  `json:"MinFileSizeKB"`
	MaxEdge       int  `json:"MaxEdge"`
	JPEGQuality   int  `json:"JPEGQuality"`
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
		Enabled:       true,
		MinFileSizeKB: 512,
		MaxEdge:       2560,
		JPEGQuality:   85,
	}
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
