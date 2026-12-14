# mattermost-plugin-compression

A Mattermost plugin that compresses images on upload, using the
`FileWillBeUploaded` hook: the file never reaches the file store in a
half-processed state.

Supported input formats:

- JPEG, PNG, WebP — decoded with `github.com/disintegration/imaging`
  using `imaging.AutoOrientation(true)`, so EXIF orientation is applied
  to the pixels. PNG files are re-encoded without loss (with
  `png.BestCompression`), JPEG files are re-encoded with the configured
  quality.
- HEIC, HEIF (iPhone and modern Android) — decoded with
  `github.com/gen2brain/heic` (pure Go, no CGO), then converted to JPEG.
  If the library is missing or the file cannot be decoded, the original
  is kept.

Files that are not supported, too small (below the configured minimum
size), or whose compressed version would not be smaller than the
original are stored unchanged. Each compression is bounded by a 5
second timeout; on timeout the original is kept, so uploads on slow
mobile connections are not aborted.

## Building

Mattermost does not localize `plugin.json`: the plugin name, description
and the settings shown in the System Console are taken verbatim from
the manifest baked into the bundle. Settings therefore cannot be made
multilingual in a single archive, so `make package` builds two of them:

- `compression-RUS-<version>.tar.gz` — `plugin.rus.json`, fallback
  language `ru`
- `compression-ENG-<version>.tar.gz` — `plugin.json`, fallback
  language `en`

The packages differ only in the manifest language and in the baked
fallback language for global strings (the `/compression-stats` command
name). The command response itself is localized from each user's
Mattermost locale (en/ru) at runtime in both packages.

`make build` builds a single bundle directory (`dist/compression/`)
with the default Russian manifest; use `make package-language` with
`LANGUAGE=`, `PACKAGE=` and `MANIFEST=` to pack one language.

## Build size

The plugin binary embeds the pure-Go WASM runtime of
`github.com/gen2brain/heic`, so each language bundle
(`dist/compression-RUS-<version>.tar.gz` /
`dist/compression-ENG-<version>.tar.gz` from `make package`) is large:
each stripped architecture binary is roughly 22 MB (about 43 MB of
binaries per bundle, ~16 MB as a `.tar.gz`). If the System Console
refuses to upload the plugin archive with `413 Request Entity Too
Large`, raise the limit for the server/web server (e.g.
`client_max_body_size` in Nginx, or the plugin upload limit in the
System Console) or install the plugin with `mmctl plugin add
<archive>`.

## Settings

- **Compress images** (on) — master switch.
- **Longest edge (pixels)** (2560) — images larger than this are scaled down; smaller images are never enlarged.
- **Photo quality (JPEG)** (85) — quality for JPEG re-encoding and HEIC→JPEG conversion.
- **Only compress files above (KB)** (512) — smaller files are stored untouched.
- **Compress this many images at the same time** (4) — maximum number of concurrent compressions; above the limit, files are stored as sent.
- **Convert PNGs without transparency to JPEG** (off) — opaque PNG screenshots can be stored as JPEG (extension becomes `.jpg`).
- **Exclude channels (ID via comma)** (empty) — uploads in these channels are skipped entirely.
- **Compress videos** (on) — re-encodes video uploads via ffmpeg (H.264/H.265/AV1 selection, max height, CRF, audio bitrate).
- **Largest video height (pixels)** (1080), **Video format** (h264), **Video quality** (23), **Sound quality (bitrate)** (128), **Give up converting after (seconds)** (240), **Do not convert videos larger than (MB)** (2048), **Convert this many videos at the same time** (1).

Video conversion needs `ffmpeg` on the server. If ffmpeg is missing (or the **Compress videos** setting is off), videos are stored as sent. If a conversion fails, the upload is rejected (unlike images, which never fail an upload).

Invalid values are ignored and replaced by the defaults; a warning naming the setting is written to the server log.

`/compression-stats` (slash command) reports how many files were compressed and how many bytes were saved.

## Privacy

Re-encoding always drops EXIF metadata: JPEG and PNG outputs are produced by
the Go imaging encoders, and the HEIC path converts to JPEG, so EXIF tags
(including GPS coordinates, device model and capture time) are removed.
