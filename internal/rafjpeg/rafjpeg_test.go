package rafjpeg_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/volodymyrsmirnov/choix/internal/platform/platformtest"
	"github.com/volodymyrsmirnov/choix/internal/rafjpeg"
)

func TestEmbedded_ReturnsTheHeaderJPEG(t *testing.T) {
	jpg := platformtest.MakeJPEG(t, 160, 120)
	got, err := rafjpeg.Embedded(platformtest.MakeRAF(t, jpg))
	if err != nil {
		t.Fatalf("Embedded: %v", err)
	}
	if !bytes.Equal(got, jpg) {
		t.Fatal("returned JPEG differs from the embedded one")
	}
}

// write writes data as a RAF in a new directory and returns its path.
func write(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "DSCF0001.RAF")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEmbedded_RefusesWhatIsNotAPreview(t *testing.T) {
	good, err := os.ReadFile(platformtest.MakeRAF(t, platformtest.MakeJPEG(t, 64, 48)))
	if err != nil {
		t.Fatal(err)
	}
	patched := func(f func(b []byte)) []byte {
		b := bytes.Clone(good)
		f(b)
		return b
	}
	cases := map[string][]byte{
		"empty":             nil,
		"short header":      good[:60],
		"bad magic":         patched(func(b []byte) { copy(b, "NOTAFUJIFILMRAW!") }),
		"offset past end":   patched(func(b []byte) { binary.BigEndian.PutUint32(b[84:], uint32(len(good))) }),
		"length past end":   patched(func(b []byte) { binary.BigEndian.PutUint32(b[88:], uint32(len(good))) }),
		"zero length":       patched(func(b []byte) { binary.BigEndian.PutUint32(b[88:], 0) }),
		"not a JPEG":        patched(func(b []byte) { b[148] = 0 }),
		"header unparsable": patched(func(b []byte) { copy(b[150:], bytes.Repeat([]byte{0xFF}, 40)) }),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := rafjpeg.Embedded(write(t, data)); !errors.Is(err, rafjpeg.ErrNoPreview) {
				t.Fatalf("Embedded = %v; want ErrNoPreview", err)
			}
		})
	}
}

func TestEmbedded_MissingFileIsNotErrNoPreview(t *testing.T) {
	_, err := rafjpeg.Embedded(filepath.Join(t.TempDir(), "gone.RAF"))
	if err == nil || errors.Is(err, rafjpeg.ErrNoPreview) {
		t.Fatalf("Embedded = %v; want an open error", err)
	}
}

func TestIs(t *testing.T) {
	for path, want := range map[string]bool{"a.RAF": true, "a.raf": true, "d/x.Raf": true, "a.dng": false, "a.raf.jpg": false, "raf": false, "": false} {
		if got := rafjpeg.Is(path); got != want {
			t.Errorf("Is(%q) = %v; want %v", path, got, want)
		}
	}
}
