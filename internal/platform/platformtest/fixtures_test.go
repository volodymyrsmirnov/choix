package platformtest_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"image/jpeg"
	"os"
	"testing"

	"github.com/volodymyrsmirnov/choix/internal/platform"
	"github.com/volodymyrsmirnov/choix/internal/platform/platformtest"
)

func TestMakeJPEG_Decodes(t *testing.T) {
	data := platformtest.MakeJPEG(t, 40, 30)
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 40 || b.Dy() != 30 {
		t.Fatalf("size = %dx%d; want 40x30", b.Dx(), b.Dy())
	}
}

func TestMakeRAF_HeaderOffsets(t *testing.T) {
	preview := platformtest.MakeJPEG(t, 32, 24)
	path := platformtest.MakeRAF(t, preview)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read RAF: %v", err)
	}
	if got := string(data[:16]); got != "FUJIFILMCCD-RAW " {
		t.Fatalf("magic = %q", got)
	}
	off := binary.BigEndian.Uint32(data[84:88])
	n := binary.BigEndian.Uint32(data[88:92])
	if off != 148 {
		t.Fatalf("JPEG offset = %d; want 148", off)
	}
	if int(n) != len(preview) {
		t.Fatalf("JPEG length = %d; want %d", n, len(preview))
	}
	if !bytes.Equal(data[off:off+n], preview) {
		t.Fatal("JPEG at the recorded offset differs from the input")
	}
}

// tiffIFD is one parsed IFD: tag → raw 4-byte value field (or offset), plus
// the type and count needed to read it.
type tiffIFD struct {
	entries map[uint16]tiffEntry
	next    uint32
}

type tiffEntry struct {
	typ   uint16
	count uint32
	value []byte // the entry's 4-byte value/offset field
}

func readIFD(t *testing.T, data []byte, off uint32) tiffIFD {
	t.Helper()
	le := binary.LittleEndian
	if int(off)+2 > len(data) {
		t.Fatalf("IFD offset %d past end (%d bytes)", off, len(data))
	}
	n := uint32(le.Uint16(data[off:]))
	ifd := tiffIFD{entries: map[uint16]tiffEntry{}}
	for i := range n {
		e := data[off+2+12*i : off+2+12*i+12]
		ifd.entries[le.Uint16(e)] = tiffEntry{typ: le.Uint16(e[2:]), count: le.Uint32(e[4:]), value: e[8:12]}
	}
	ifd.next = le.Uint32(data[off+2+12*n:])
	return ifd
}

// uint reads a SHORT or LONG entry with count 1.
func (d tiffIFD) uint(t *testing.T, tag uint16) uint32 {
	t.Helper()
	e, ok := d.entries[tag]
	if !ok {
		t.Fatalf("tag 0x%04X missing", tag)
	}
	if e.count != 1 {
		t.Fatalf("tag 0x%04X count = %d; want 1", tag, e.count)
	}
	switch e.typ {
	case 3:
		return uint32(binary.LittleEndian.Uint16(e.value))
	case 4:
		return binary.LittleEndian.Uint32(e.value)
	}
	t.Fatalf("tag 0x%04X type = %d; want SHORT or LONG", tag, e.typ)
	return 0
}

// strip returns the bytes of an IFD's single strip.
func (d tiffIFD) strip(t *testing.T, data []byte) []byte {
	t.Helper()
	off, n := d.uint(t, 0x0111), d.uint(t, 0x0117)
	if int(off)+int(n) > len(data) {
		t.Fatalf("strip %d+%d past end (%d bytes)", off, n, len(data))
	}
	return data[off : off+n]
}

// MakeNativeDNG writes IFD0 as the JPEG preview (NewSubFileType 1, DNG
// version, orientation) and one SubIFD as the uncompressed raw image, ahead
// of the raw pixels; the fake finds the preview as the widest embedded JPEG.
func TestMakeNativeDNG(t *testing.T) {
	path := platformtest.MakeNativeDNG(t, platformtest.NativeDNG{Width: 120, Height: 80, RawWidth: 30, RawHeight: 20, Orientation: 6})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data[:4]) != "II*\x00" {
		t.Fatalf("header %q; want a little-endian TIFF", data[:4])
	}
	ifd0Off := binary.LittleEndian.Uint32(data[4:])
	ifd0 := readIFD(t, data, ifd0Off)
	if ifd0.uint(t, 0x00FE) != 1 || ifd0.uint(t, 0x0112) != 6 || ifd0.uint(t, 0x0100) != 120 || ifd0.uint(t, 0x0101) != 80 {
		t.Fatal("IFD0 is not a 120x80 preview with orientation 6")
	}
	if v := ifd0.entries[0xC612]; v.count != 4 || !bytes.Equal(v.value, []byte{1, 4, 0, 0}) {
		t.Fatalf("DNGVersion = %+v; want 1.4.0.0", v)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(ifd0.strip(t, data)))
	if err != nil || cfg.Width != 120 || cfg.Height != 80 {
		t.Fatalf("preview = %dx%d, %v; want a 120x80 JPEG", cfg.Width, cfg.Height, err)
	}
	raw := readIFD(t, data, ifd0.uint(t, 0x014A))
	if raw.uint(t, 0x00FE) != 0 || raw.uint(t, 0x0100) != 30 || raw.uint(t, 0x0101) != 20 || raw.uint(t, 0x0103) != 1 {
		t.Fatal("SubIFD is not the uncompressed 30x20 raw image")
	}
	if pixels := raw.strip(t, data); len(pixels) != 3*30*20 || raw.uint(t, 0x0111) < ifd0Off {
		t.Fatalf("raw strip of %d bytes at %d; want 1800 bytes after IFD0 (%d)", len(pixels), raw.uint(t, 0x0111), ifd0Off)
	}

	s := &platformtest.Stills{ReadPaths: true}
	img, err := s.Thumbnail(context.Background(), platform.ImageInput{Path: path, Embedded: true}, 64, platform.FitWidth)
	if err != nil || img.Width != 64 || img.Height != 43 {
		t.Fatalf("Thumbnail = %dx%d, %v; want 64x43 from the 120x80 preview", img.Width, img.Height, err)
	}
}
