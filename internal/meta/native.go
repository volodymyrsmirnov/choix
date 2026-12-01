package meta

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/volodymyrsmirnov/choix/internal/platform"
	"github.com/volodymyrsmirnov/choix/internal/rafjpeg"
)

// Reader produces a file's metadata record: a JSON array holding one object
// keyed like exiftool's `-j -G -n` output. Parse reads it.
type Reader interface {
	Read(ctx context.Context, absPath string) ([]byte, error)
}

// NativeReader reads metadata through ImageIO (stills) and AVFoundation
// (videos) and maps it to exiftool's keys, so the record it writes and the
// one v1 wrote through exiftool parse to the same values — device_key
// above all.
type NativeReader struct {
	Stills platform.Stills
	Video  platform.Video
}

var _ Reader = (*NativeReader)(nil)

// videoExts are the extensions read through AVFoundation.
var videoExts = map[string]bool{".mov": true, ".mp4": true, ".m4v": true}

// Read returns the native record of the file at absPath:
//
//   - a video (.mov, .mp4, .m4v): Video.Properties and the movie header;
//   - any still, camera RAWs included: the file's own properties.
func (n *NativeReader) Read(ctx context.Context, absPath string) ([]byte, error) {
	st, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	fi := FileInfo{Name: filepath.Base(absPath), ModTime: st.ModTime()}

	var rec map[string]any
	if videoExts[strings.ToLower(filepath.Ext(absPath))] {
		rec, err = n.readVideo(ctx, absPath, fi)
	} else {
		rec, err = n.readStill(ctx, absPath, fi)
	}
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal([]map[string]any{rec})
	if err != nil {
		return nil, fmt.Errorf("encode record: %w", err)
	}
	return out, nil
}

func (n *NativeReader) readVideo(ctx context.Context, absPath string, fi FileInfo) (map[string]any, error) {
	props, err := n.Video.Properties(ctx, absPath)
	if err != nil {
		return nil, fmt.Errorf("video properties: %w", err)
	}
	// A movie AVFoundation reads but whose header this parser cannot find
	// keeps its other metadata; its capture time falls back to the file's,
	// as exiftool's does when it finds no QuickTime dates. A cancellation is
	// not a missing header: it is returned so the row stays pending.
	mh, err := readMovieHeader(ctx, absPath)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("movie header: %w", ctxErr)
	}
	if err != nil {
		slog.Warn("metadata: movie header unreadable; using the file time", "path", absPath, "err", err)
		mh = MovieHeader{}
	}
	return FromAVAsset(props, mh, fi), nil
}

// readStill reads a still's properties from the file itself. A camera RAW
// included: ImageIO reads make, model, serial, dates and GPS from the RAW
// container. Its size is what ImageIO reports, {Exif} PixelXDimension
// first: for a RAF that is still the embedded JPEG's, as in v1; for most
// other RAWs the image size (spec 2026-12-01 §4).
//
// A RAF whose container ImageIO cannot read (an error, or properties without
// a make: macOS 15 and recent X-Trans RAFs) is read from the JPEG behind its
// header instead, as 2.3 read every RAF; it carries the same make, model,
// serial and dates.
func (n *NativeReader) readStill(ctx context.Context, absPath string, fi FileInfo) (map[string]any, error) {
	props, err := n.Stills.Properties(ctx, platform.ImageInput{Path: absPath})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("image properties: %w", ctxErr)
	}
	if (err != nil || !hasMake(props)) && rafjpeg.Is(absPath) {
		jpg, jerr := rafjpeg.Embedded(absPath)
		switch {
		case jerr == nil:
			jprops, jerr := n.Stills.Properties(ctx, platform.ImageInput{Data: jpg})
			switch {
			case jerr == nil:
				props, err = jprops, nil
			case err == nil:
				// The container named no camera and its JPEG cannot be
				// read either: a failure (retried after an upgrade), not a
				// record of an unknown camera.
				err = fmt.Errorf("embedded JPEG: %w", jerr)
			}
		case !errors.Is(jerr, rafjpeg.ErrNoPreview):
			// An I/O error (the volume went away): not this file's fault,
			// and never a record without its camera.
			return nil, fmt.Errorf("embedded JPEG: %w", jerr)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("image properties: %w", ctxErr)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("image properties: %w", err)
	}
	return FromImageIO(props, fi), nil
}

// hasMake reports whether ImageIO's properties name the camera's make.
func hasMake(props map[string]any) bool {
	tiff, _ := props["{TIFF}"].(map[string]any)
	s, _ := tiff["Make"].(string)
	return strings.TrimSpace(s) != ""
}
