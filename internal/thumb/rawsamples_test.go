//go:build darwin

package thumb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/volodymyrsmirnov/choix/internal/meta"
	"github.com/volodymyrsmirnov/choix/internal/platform/darwin/imageio"
	"github.com/volodymyrsmirnov/choix/internal/scanner"
)

// rawSampleBudget is how long the 1600 px tier of one sample may take: the
// embedded preview comes back in well under it, a RAW decode does not
// always.
const rawSampleBudget = time.Second

// minEmbeddedWidth is the narrowest embedded preview among the samples (a
// phone DNG's 680 px), rounded down.
const minEmbeddedWidth = 640

// TestRawSamples checks every camera RAW in the folder CHOIX_RAW_SAMPLES
// names (the public samples listed in testdata/rawsamples.txt, fetched by
// `task rawsamples:fetch`) through the real ImageIO, the way the app reads
// them: the metadata names a camera and a capture time, the full-size tier
// is the size testdata/rawsamples.txt pins (the camera's largest preview,
// so a RAW decode in its place fails), each smaller tier is that preview
// brought to its limit, and the 1600 px one comes back quickly. It skips when the variable is unset; nothing is written
// to the folder.
func TestRawSamples(t *testing.T) {
	dir := os.Getenv("CHOIX_RAW_SAMPLES")
	if dir == "" {
		t.Skip("CHOIX_RAW_SAMPLES is not set (task rawsamples:fetch, then task test:rawsamples)")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	want := rawSampleSizes(t)
	macOS := macOSMajor(t)
	stills := imageio.New()
	ctx := context.Background()
	n := 0
	for _, e := range entries {
		if e.IsDir() || !scanner.IsRaw(e.Name()) {
			continue
		}
		n++
		path := filepath.Join(dir, e.Name())
		t.Run(e.Name(), func(t *testing.T) {
			if need := want[e.Name()].minMacOS; macOS < need {
				t.Skipf("needs macOS %d (this is %d): ImageIO here cannot read it", need, macOS)
			}
			// The metadata the app stores, through the app's reader (with
			// its RAF fallback).
			rec, err := (&meta.NativeReader{Stills: stills}).Read(ctx, path)
			if err != nil {
				t.Fatalf("metadata: %v", err)
			}
			m, err := meta.Parse(rec)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			camera := strings.TrimSpace(m.Make + " " + m.Model)
			if strings.TrimSpace(m.Make) == "" || strings.TrimSpace(m.Model) == "" {
				t.Errorf("camera = %q; want a make and a model", camera)
			}
			if m.DateTimeOriginal.IsZero() {
				t.Errorf("no DateTimeOriginal")
			}

			sizes := make([]string, 0, 3)
			widths, heights := map[int]int{}, map[int]int{}
			for _, limit := range []int{WidthFullJPEG, WidthPreview, WidthThumb} {
				start := time.Now()
				img, err := Photo(ctx, stills, path, limit)
				took := time.Since(start)
				if err != nil {
					t.Fatalf("Photo(%d): %v", limit, err)
				}
				if img.Width <= 0 || img.Width > limit || img.Height <= 0 {
					t.Errorf("tier %d is %dx%d; want a width in 1..%d", limit, img.Width, img.Height, limit)
				}
				if limit == WidthPreview && took > rawSampleBudget {
					t.Errorf("tier %d took %v; want under %v", limit, took, rawSampleBudget)
				}
				widths[limit], heights[limit] = img.Width, img.Height
				sizes = append(sizes, fmt.Sprintf("%dx%d", img.Width, img.Height))
			}
			// The full tier is the largest preview the camera stored (no
			// camera embeds less than 640 px; a 160 px EXIF thumbnail would
			// mean the preview was missed), and each smaller tier is that
			// preview brought to its limit.
			full := widths[WidthFullJPEG]
			if w, ok := want[e.Name()]; ok && sizes[0] != w.full {
				t.Errorf("full tier %s; want %s (testdata/rawsamples.txt)", sizes[0], w.full)
			}
			if full < minEmbeddedWidth {
				t.Errorf("full tier %d wide; want the embedded preview, at least %d", full, minEmbeddedWidth)
			}
			for _, limit := range []int{WidthPreview, WidthThumb} {
				// Same shape as the full tier, within ImageIO's rounding: a
				// sideways tier fails here.
				wantH := float64(heights[WidthFullJPEG]) * float64(widths[limit]) / float64(full)
				if d := float64(heights[limit]) - wantH; d > 1.5 || d < -1.5 {
					t.Errorf("tier %d is %dx%d; want the full tier's shape (height %.0f)", limit, widths[limit], heights[limit], wantH)
				}
				if want := min(limit, full); widths[limit] != want {
					t.Errorf("tier %d is %d wide; want %d", limit, widths[limit], want)
				}
			}
			t.Logf("%s: %s", camera, strings.Join(sizes, ", "))
		})
	}
	if n == 0 {
		t.Fatalf("%s holds no camera RAW", dir)
	}
	exts := map[string]bool{}
	for _, e := range entries {
		exts[strings.ToLower(filepath.Ext(e.Name()))] = true
	}
	var missing []string
	for _, ext := range []string{".raf", ".dng", ".cr2", ".cr3", ".nef", ".nrw", ".arw", ".orf", ".rw2", ".pef"} {
		if !exts[ext] {
			missing = append(missing, ext)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Logf("no sample of %s", strings.Join(missing, ", "))
	}
}

// rawSample is one line of testdata/rawsamples.txt.
type rawSample struct {
	full     string // the expected full-size tier, "WxH"
	minMacOS int    // the first macOS whose ImageIO reads it (14 when any does)
}

// rawSampleSizes reads testdata/rawsamples.txt by local name: each
// sample's expected full-size tier, measured from its embedded JPEGs
// independently of ImageIO, and the macOS it needs.
func rawSampleSizes(t *testing.T) map[string]rawSample {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "rawsamples.txt"))
	if err != nil {
		t.Fatalf("read the sample list: %v", err)
	}
	out := map[string]rawSample{}
	for line := range strings.SplitSeq(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if len(f) != 6 {
			t.Fatalf("sample list line %q: want 6 fields", line)
		}
		need, err := strconv.Atoi(strings.TrimPrefix(f[4], "macos"))
		if err != nil {
			t.Fatalf("sample list line %q: macOS field: %v", line, err)
		}
		out[f[0]] = rawSample{full: f[3], minMacOS: need}
	}
	return out
}

// macOSMajor returns the running macOS's major version.
func macOSMajor(t *testing.T) int {
	t.Helper()
	v, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		t.Fatalf("macOS version: %v", err)
	}
	major, _, _ := strings.Cut(v, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		t.Fatalf("macOS version %q: %v", v, err)
	}
	return n
}
