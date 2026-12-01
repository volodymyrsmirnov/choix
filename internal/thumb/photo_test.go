package thumb

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/volodymyrsmirnov/choix/internal/platform"
	"github.com/volodymyrsmirnov/choix/internal/platform/platformtest"
)

func TestPhoto_Full4096FollowsSourceKind(t *testing.T) {
	ctx := context.Background()

	t.Run("HEIC by long side", func(t *testing.T) {
		heic := filepath.Join(t.TempDir(), "IMG_0001.HEIC")
		if err := os.WriteFile(heic, []byte("not decoded by the fake"), 0o600); err != nil {
			t.Fatal(err)
		}
		s := &platformtest.Stills{Props: map[string]map[string]any{heic: {"PixelWidth": 100, "PixelHeight": 8000}}}
		img, err := Photo(ctx, s, heic, WidthFullJPEG)
		if err != nil {
			t.Fatalf("Photo: %v", err)
		}
		calls := s.Calls()
		if len(calls) != 1 || calls[0].Path != heic || calls[0].Limit != 4096 || calls[0].Fit != platform.FitLongSide {
			t.Fatalf("calls = %+v; want one Path call (4096, FitLongSide)", calls)
		}
		if img.Width != 51 || img.Height != 4096 {
			t.Fatalf("image = %dx%d; want 51x4096", img.Width, img.Height)
		}
	})

	t.Run("RAF by width on the embedded JPEG", func(t *testing.T) {
		raf := platformtest.MakeRAF(t, platformtest.MakeJPEG(t, 600, 400))
		s := &platformtest.Stills{ReadPaths: true}
		img, err := Photo(ctx, s, raf, WidthFullJPEG)
		if err != nil {
			t.Fatalf("Photo: %v", err)
		}
		calls := s.Calls()
		if len(calls) != 1 || calls[0].Path != raf || !calls[0].Embedded || calls[0].Limit != 4096 || calls[0].Fit != platform.FitWidth {
			t.Fatalf("calls = %+v; want one embedded Path call (4096, FitWidth)", calls)
		}
		if img.Width != 600 || img.Height != 400 {
			t.Fatalf("image = %dx%d; want 600x400 (never upscaled)", img.Width, img.Height)
		}
	})
}

// Every camera RAW, whatever its extension's case, is made from its embedded
// preview by path and bounded by width; one call, no fallback in Go.
func TestPhoto_RAWUsesTheEmbeddedPreviewByWidth(t *testing.T) {
	for _, name := range []string{"A.RAF", "A.dng", "A.CR2", "A.Cr3", "A.NEF", "A.nrw", "A.ARW", "A.ORF", "A.RW2", "A.PEF"} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), name)
			s := &platformtest.Stills{Props: map[string]map[string]any{p: {"PixelWidth": 6000, "PixelHeight": 4000, "Orientation": 6}}}
			img, err := Photo(context.Background(), s, p, WidthPreview)
			if err != nil {
				t.Fatalf("Photo: %v", err)
			}
			calls := s.Calls()
			if len(calls) != 1 || calls[0].Path != p || !calls[0].Embedded || calls[0].Fit != platform.FitWidth || calls[0].Limit != WidthPreview {
				t.Fatalf("calls = %+v; want one embedded Path call (%d, FitWidth)", calls, WidthPreview)
			}
			// Orientation 6 turns the 6000x4000 preview to portrait.
			if img.Width != WidthPreview || img.Height != 2400 {
				t.Fatalf("image = %dx%d; want %dx2400", img.Width, img.Height, WidthPreview)
			}
		})
	}
}

// Other stills are decoded in full: their embedded preview is a small EXIF
// thumbnail.
func TestPhoto_OtherStillsAreDecodedByLongSide(t *testing.T) {
	for _, name := range []string{"a.jpg", "a.JPEG", "a.heic", "a.tif", "a.png"} {
		p := filepath.Join(t.TempDir(), name)
		s := &platformtest.Stills{Props: map[string]map[string]any{p: {"PixelWidth": 400, "PixelHeight": 800}}}
		if _, err := Photo(context.Background(), s, p, WidthThumb); err != nil {
			t.Fatalf("%s: Photo: %v", name, err)
		}
		if c := s.Calls(); len(c) != 1 || c[0].Embedded || c[0].Fit != platform.FitLongSide {
			t.Fatalf("%s: calls = %+v; want one full decode (FitLongSide)", name, c)
		}
	}
}

func TestPhoto_NilStillsIsError(t *testing.T) {
	if _, err := Photo(context.Background(), nil, "/x/a.jpg", WidthThumb); err == nil {
		t.Fatal("Photo without Stills: want an error")
	}
}

func TestPhoto_CancelledReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	raf := platformtest.MakeRAF(t, platformtest.MakeJPEG(t, 64, 64))
	_, err := Photo(ctx, &platformtest.Stills{}, raf, WidthThumb)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Photo = %v; want context.Canceled", err)
	}
}

// A RAF this macOS cannot read (ImageIO fails on it) falls back to the JPEG
// behind its header, by width, as 2.3 read every RAF.
func TestPhoto_UnreadableRAFFallsBackToItsEmbeddedJPEG(t *testing.T) {
	raf := platformtest.MakeRAF(t, platformtest.MakeJPEG(t, 600, 400))
	s := &platformtest.Stills{Fail: map[string]error{raf: errors.New("ImageIO made no thumbnail")}}
	img, err := Photo(context.Background(), s, raf, WidthThumb)
	if err != nil {
		t.Fatalf("Photo: %v", err)
	}
	calls := s.Calls()
	if len(calls) != 2 || calls[0].Path != raf || calls[1].Path != "" || calls[1].Data == nil || calls[1].Fit != platform.FitWidth {
		t.Fatalf("calls = %+v; want the path, then the embedded JPEG by width", calls)
	}
	if img.Width != 256 || img.Height != 171 {
		t.Fatalf("image = %dx%d; want 256x171", img.Width, img.Height)
	}
}

// Only a RAF has that fallback; any other RAW ImageIO cannot read fails.
func TestPhoto_UnreadableOtherRAWFails(t *testing.T) {
	p := filepath.Join(t.TempDir(), "DSC_0001.NEF")
	s := &platformtest.Stills{Fail: map[string]error{p: errors.New("ImageIO made no thumbnail")}}
	if _, err := Photo(context.Background(), s, p, WidthThumb); err == nil {
		t.Fatal("Photo: want an error")
	}
	if n := len(s.Calls()); n != 1 {
		t.Fatalf("%d calls; want 1", n)
	}
}
