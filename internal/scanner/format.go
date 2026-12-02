package scanner

import (
	"path/filepath"
	"strings"
)

// FormatInfo classifies a media file by Kind ('photo'|'video') and
// Format (a small enum: 'raf'|'heic'|'jpeg'|'png'|'mov'|'mp4'). Raw marks a
// camera RAW, whose thumbnails are made from the JPEG preview the camera
// embedded in it.
type FormatInfo struct {
	Kind   string // 'photo' | 'video'
	Format string // 'raf' | 'heic' | 'jpeg' | 'png' | 'mov' | 'mp4'
	Raw    bool
}

// raw is the FormatInfo of every camera RAW. Each is stored with format
// "raf", as DNG always was: nothing that reads the format tells RAW formats
// apart, so no new value is needed and older builds read the rows as they
// are (spec 2026-12-01 §3).
var raw = FormatInfo{Kind: "photo", Format: "raf", Raw: true}

// extTable maps lowercased extension (with leading dot) to FormatInfo.
// Keep values aligned with the v1 storage enum on files.kind/files.format.
var extTable = map[string]FormatInfo{
	".raf":  raw, // Fujifilm
	".dng":  raw, // any maker
	".cr2":  raw, // Canon
	".cr3":  raw, // Canon
	".nef":  raw, // Nikon
	".nrw":  raw, // Nikon compacts
	".arw":  raw, // Sony
	".orf":  raw, // Olympus, OM System
	".rw2":  raw, // Panasonic
	".pef":  raw, // Pentax
	".heic": {Kind: "photo", Format: "heic"},
	".heif": {Kind: "photo", Format: "heic"},
	".jpg":  {Kind: "photo", Format: "jpeg"},
	".jpeg": {Kind: "photo", Format: "jpeg"},
	".tiff": {Kind: "photo", Format: "jpeg"},
	".tif":  {Kind: "photo", Format: "jpeg"},
	".png":  {Kind: "photo", Format: "png"},
	".mov":  {Kind: "video", Format: "mov"},
	".mp4":  {Kind: "video", Format: "mp4"},
	".m4v":  {Kind: "video", Format: "mp4"},
}

// DetectFromExt inspects the file extension (case-insensitive) and returns
// the matching FormatInfo. Returns ok=false when the extension is empty or
// not recognized as media.
func DetectFromExt(name string) (FormatInfo, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return FormatInfo{}, false
	}
	fi, ok := extTable[ext]
	return fi, ok
}

// IsRaw reports whether name has the extension of a supported camera RAW,
// compared case-insensitively.
func IsRaw(name string) bool {
	fi, ok := DetectFromExt(name)
	return ok && fi.Raw
}
