// Package rafjpeg reads the JPEG a Fujifilm RAF stores behind its fixed
// header. It is the fallback for a RAF the installed macOS cannot read: on
// macOS 15, ImageIO returns neither properties nor a thumbnail for recent
// X-Trans RAFs (X-T2 and later), and 2.3 and earlier read every RAF this
// way. Pure Go; the file is opened read-only and nothing is written.
package rafjpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoPreview reports a file that is not a RAF, or whose header does not
// point at a JPEG inside it.
var ErrNoPreview = errors.New("rafjpeg: no embedded JPEG")

// MaxBytes is the largest embedded JPEG that is read.
const MaxBytes = 64 << 20

// RAF header layout: a 16-byte magic, then, among other fields, the
// big-endian offset (byte 84) and length (byte 88) of the embedded JPEG.
const (
	magic     = "FUJIFILMCCD-RAW "
	offsetPos = 84
	lengthPos = 88
	headerLen = lengthPos + 4
)

// Embedded returns the JPEG the RAF at path stores behind its header. It is
// ErrNoPreview when the file is not a RAF or the header points outside the
// file, at no JPEG, or at one whose header does not parse; any other error
// is an I/O error.
func Embedded(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // an original chosen by the caller; only read
	if err != nil {
		return nil, fmt.Errorf("rafjpeg: open: %w", err)
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("rafjpeg: stat: %w", err)
	}
	size := st.Size()

	h := make([]byte, headerLen)
	if _, err := f.ReadAt(h, 0); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w: short header", ErrNoPreview)
		}
		return nil, fmt.Errorf("rafjpeg: read header: %w", err)
	}
	if string(h[:len(magic)]) != magic {
		return nil, fmt.Errorf("%w: not a RAF", ErrNoPreview)
	}
	off := int64(binary.BigEndian.Uint32(h[offsetPos:]))
	n := int64(binary.BigEndian.Uint32(h[lengthPos:]))
	if n < 4 || n > MaxBytes || off > size || n > size-off {
		return nil, fmt.Errorf("%w: %d bytes at offset %d outside the file", ErrNoPreview, n, off)
	}
	data := make([]byte, n)
	if _, err := f.ReadAt(data, off); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w: the file shrank", ErrNoPreview)
		}
		return nil, fmt.Errorf("rafjpeg: read JPEG: %w", err)
	}
	if data[0] != 0xFF || data[1] != 0xD8 {
		return nil, fmt.Errorf("%w: data at offset %d is not a JPEG", ErrNoPreview, off)
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("%w: JPEG header: %v", ErrNoPreview, err)
	}
	return data, nil
}

// Is reports whether path names a Fujifilm RAF (.raf, any case).
func Is(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".raf")
}
