//go:build darwin

package thumb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/volodymyrsmirnov/choix/internal/platform"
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
			props, err := stills.Properties(ctx, platform.ImageInput{Path: path})
			if err != nil {
				t.Fatalf("Properties: %v", err)
			}
			tiff, _ := props["{TIFF}"].(map[string]any)
			exif, _ := props["{Exif}"].(map[string]any)
			camera := strings.TrimSpace(asString(tiff["Make"]) + " " + asString(tiff["Model"]))
			if asString(tiff["Make"]) == "" || asString(tiff["Model"]) == "" {
				t.Errorf("camera = %q; want a make and a model", camera)
			}
			if asString(exif["DateTimeOriginal"]) == "" {
				t.Errorf("no DateTimeOriginal")
			}

			sizes := make([]string, 0, 3)
			widths := map[int]int{}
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
				widths[limit] = img.Width
				sizes = append(sizes, fmt.Sprintf("%dx%d", img.Width, img.Height))
			}
			// The full tier is the largest preview the camera stored (no
			// camera embeds less than 640 px; a 160 px EXIF thumbnail would
			// mean the preview was missed), and each smaller tier is that
			// preview brought to its limit.
			full := widths[WidthFullJPEG]
			if w, ok := want[e.Name()]; ok && sizes[0] != w {
				t.Errorf("full tier %s; want %s (testdata/rawsamples.txt)", sizes[0], w)
			}
			if full < minEmbeddedWidth {
				t.Errorf("full tier %d wide; want the embedded preview, at least %d", full, minEmbeddedWidth)
			}
			for _, limit := range []int{WidthPreview, WidthThumb} {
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

// rawSampleSizes reads testdata/rawsamples.txt: each sample's expected
// full-size tier ("WxH"), measured from its embedded JPEGs independently of
// ImageIO, by local name.
func rawSampleSizes(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "rawsamples.txt"))
	if err != nil {
		t.Fatalf("read the sample list: %v", err)
	}
	out := map[string]string{}
	for line := range strings.SplitSeq(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		if len(f) != 5 {
			t.Fatalf("sample list line %q: want 5 fields", line)
		}
		out[f[0]] = f[3]
	}
	return out
}

func asString(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}
