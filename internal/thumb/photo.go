package thumb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/volodymyrsmirnov/choix/internal/platform"
	"github.com/volodymyrsmirnov/choix/internal/rafjpeg"
	"github.com/volodymyrsmirnov/choix/internal/scanner"
)

// Photo returns a JPEG of the still at srcAbs for the tier whose number is
// limit, sized by v1's rule for the source's kind:
//
//   - A camera RAW (scanner.IsRaw) is made by ImageIO from the JPEG preview
//     the camera embedded in it, at most limit pixels wide; ImageIO decodes
//     the RAW itself only when the file has no preview.
//   - A RAF that ImageIO cannot read (macOS 15 cannot read recent X-Trans
//     RAFs) is made from the JPEG behind its header (rafjpeg), as 2.3 made
//     every RAF.
//   - Any other still (JPEG, HEIC, TIFF, PNG) is decoded in full, its long
//     side at most limit.
//
// The source is only read. Once ctx is done the result is ctx.Err().
func Photo(ctx context.Context, stills platform.Stills, srcAbs string, limit int) (platform.Image, error) {
	if stills == nil {
		return platform.Image{}, errors.New("thumbnail: no image decoder")
	}
	in := platform.ImageInput{Path: srcAbs}
	fit := platform.FitLongSide
	if scanner.IsRaw(srcAbs) {
		in.Embedded = true
		fit = platform.FitWidth
	}
	img, err := stills.Thumbnail(ctx, in, limit, fit)
	if err != nil && ctx.Err() == nil && rafjpeg.Is(srcAbs) {
		if jpg, jerr := rafjpeg.Embedded(srcAbs); jerr == nil {
			rafFallbackOnce.Do(func() {
				slog.Warn("thumb: ImageIO cannot read a RAF on this macOS; using its embedded JPEG", "err", err)
			})
			img, err = stills.Thumbnail(ctx, platform.ImageInput{Data: jpg}, limit, platform.FitWidth)
		}
	}
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return platform.Image{}, ctxErr
		}
		return platform.Image{}, fmt.Errorf("decode: %w", err)
	}
	return img, nil
}

// rafFallbackOnce logs the first RAF fallback of the process only.
var rafFallbackOnce sync.Once
