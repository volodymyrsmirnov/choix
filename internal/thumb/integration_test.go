//go:build darwin

package thumb

import (
	"testing"

	"github.com/volodymyrsmirnov/choix/internal/platform/darwin/avmedia"
	"github.com/volodymyrsmirnov/choix/internal/platform/darwin/imageio"
	"github.com/volodymyrsmirnov/choix/internal/platform/platformtest"
)

// The sizing contract holds on the real ImageIO, not only on the fake: a
// plain JPEG is bounded by its long side, a RAW's embedded preview by width
// (the generated DNG's 300x600 preview, not its 450x900 raw image).
func TestBuild_RealImageIOSizing(t *testing.T) {
	e := newBuildEnv(t)
	e.b.Stills = imageio.New()
	e.b.Video = avmedia.New()

	jpg := e.add("Day1/IMG_0001.jpg", "photo", platformtest.MakeJPEG(t, 500, 1000))
	dng := e.add("Day1/IMG_0003.DNG", "photo", fixture(t, platformtest.MakeNativeDNG(t, platformtest.NativeDNG{
		Width: 300, Height: 600, RawWidth: 450, RawHeight: 900,
	})))
	// ImageIO cannot read this synthetic RAF (as macOS 15 cannot read
	// recent X-Trans RAFs): its tiers come from the JPEG behind its header.
	raf := e.add("Day1/DSCF0002.RAF", "photo", fixture(t, platformtest.MakeRAF(t, platformtest.MakeJPEG(t, 500, 1000))))
	notJPEG := e.add("Day1/fake.jpg", "photo", []byte("this is not a JPEG"))
	for _, id := range []int64{jpg, dng, raf, notJPEG} {
		_ = e.build(id)
	}

	e.wantStatus(jpg, "thumbed")
	e.wantSize(jpg, TierThumb, 128, 256)
	e.wantSize(jpg, TierPreview, 500, 1000)
	e.wantStatus(dng, "thumbed")
	e.wantSize(dng, TierThumb, 256, 512)
	e.wantSize(dng, TierPreview, 300, 600)
	e.wantStatus(raf, "thumbed")
	e.wantSize(raf, TierThumb, 256, 512)
	e.wantSize(raf, TierPreview, 500, 1000)
	e.wantFailed(notJPEG, "")
}
