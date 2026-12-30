package profileimport

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/multi/qrcode"
	singleqrcode "github.com/makiuchi-d/gozxing/qrcode"
	"github.com/makiuchi-d/gozxing/qrcode/detector"
	"github.com/vpn-kongtrol/kongtrol/internal/config"
)

const (
	MaxQRImageSize = 10 << 20
	MaxQRPixels    = 20_000_000
	MaxQRDimension = 16_384
	MaxQRTextSize  = 16 << 10
	// maxFinderPatterns bounds the work of the Go decoder, which cannot be
	// interrupted: both of gozxing's finders weigh every group of three
	// finder-like patterns, so their time grows with the cube of how many
	// the picture holds. Measured here: 40 patterns a tenth of a second,
	// 225 nine seconds, 324 half a minute, all from images of a few KB. One
	// QR code has three; a picture with more than this is refused before
	// that search starts.
	maxFinderPatterns = 40
)

var qrDecodeSlots = make(chan struct{}, 1)

func IsQRImagePath(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg":
		return true
	}
	return false
}

func DecodeQR(ctx context.Context, encoded []byte) ([]byte, error) {
	if len(encoded) == 0 || len(encoded) > MaxQRImageSize {
		return nil, &config.ValidationError{Key: "api.err.import_qr_image_size", Args: []any{MaxQRImageSize >> 20}}
	}
	select {
	case qrDecodeSlots <- struct{}{}:
		defer func() { <-qrDecodeSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, &config.ValidationError{Key: "api.err.import_qr_busy"}
	}
	configured, format, err := image.DecodeConfig(bytes.NewReader(encoded))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, &config.ValidationError{Key: "api.err.import_qr_format"}
	}
	if configured.Width <= 0 || configured.Height <= 0 || configured.Width > MaxQRDimension || configured.Height > MaxQRDimension ||
		int64(configured.Width)*int64(configured.Height) > MaxQRPixels {
		return nil, &config.ValidationError{Key: "api.err.import_qr_dimensions", Args: []any{MaxQRPixels, MaxQRDimension}}
	}
	img, _, err := image.Decode(bytes.NewReader(encoded))
	if err != nil {
		return nil, &config.ValidationError{Key: "api.err.import_qr_format"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	bitmap, err := qrBitmap(img)
	if err != nil {
		return nil, &config.ValidationError{Key: "api.err.import_qr_none"}
	}
	if finderPatterns(bitmap, maxFinderPatterns) > maxFinderPatterns {
		return nil, &config.ValidationError{Key: "api.err.import_qr_too_many"}
	}
	hints := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER:       true,
		gozxing.DecodeHintType_POSSIBLE_FORMATS: []gozxing.BarcodeFormat{gozxing.BarcodeFormat_QR_CODE},
	}
	results, multiErr := qrcode.NewQRCodeMultiReader().DecodeMultiple(bitmap, hints)
	if multiErr != nil || len(results) == 0 {
		result, singleErr := singleqrcode.NewQRCodeReader().Decode(bitmap, hints)
		if singleErr == nil && result != nil {
			results = []*gozxing.Result{result}
		}
	}
	if len(results) == 0 {
		return nil, &config.ValidationError{Key: "api.err.import_qr_none"}
	}
	unique := map[string][]byte{}
	tooBig := false
	for _, result := range results {
		if result == nil {
			continue
		}
		text := result.GetText()
		if len(text) > MaxQRTextSize {
			tooBig = true
			continue
		}
		if !utf8.ValidString(text) {
			continue
		}
		content := []byte(text)
		if _, seen := unique[text]; seen {
			continue
		}
		if Validate("wireguard", content) == nil {
			unique[text] = content
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if tooBig && len(unique) == 0 {
		return nil, &config.ValidationError{Key: "api.err.import_qr_text", Args: []any{MaxQRTextSize >> 10}}
	}
	switch len(unique) {
	case 0:
		return nil, &config.ValidationError{Key: "api.err.import_qr_invalid"}
	case 1:
		for _, content := range unique {
			return content, nil
		}
	}
	return nil, &config.ValidationError{Key: "api.err.import_qr_multiple"}
}

// qrBitmap is the picture as gozxing reads it: black and white modules.
func qrBitmap(img image.Image) (*gozxing.BinaryBitmap, error) {
	source := gozxing.NewLuminanceSourceFromImage(img)
	return gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(source))
}

// finderPatterns counts the finder-like patterns of the picture the way
// gozxing's multi finder does: the same rows (every third one with
// TRY_HARDER), the same 1:1:3:1:1 row test and the same cross checks
// through HandlePossibleCenter, which only keeps a pattern that holds in
// both directions. It stops at limit+1, so a picture holding thousands
// costs no more than the rows up to that point. This is the row loop of
// gozxing's FindMulti (v0.1.1), without what follows it.
func finderPatterns(picture *gozxing.BinaryBitmap, limit int) int {
	bitmap, err := picture.GetBlackMatrix()
	if err != nil || bitmap == nil {
		return 0
	}
	finder := detector.NewFinderPatternFinder(bitmap, nil)
	width, height := bitmap.GetWidth(), bitmap.GetHeight()
	stateCount := make([]int, 5)
	for i := detector.FinderPatternFinder_MIN_SKIP - 1; i < height; i += detector.FinderPatternFinder_MIN_SKIP {
		detector.FinderPatternFinder_doClearCounts(stateCount)
		currentState := 0
		for j := 0; j < width; j++ {
			if bitmap.Get(j, i) {
				if currentState&1 == 1 {
					currentState++
				}
				stateCount[currentState]++
			} else if currentState&1 == 0 {
				if currentState == 4 {
					if detector.FinderPatternFinder_foundPatternCross(stateCount) && finder.HandlePossibleCenter(stateCount, i, j) {
						currentState = 0
						detector.FinderPatternFinder_doClearCounts(stateCount)
					} else {
						detector.FinderPatternFinder_doShiftCounts2(stateCount)
						currentState = 3
					}
				} else {
					currentState++
					stateCount[currentState]++
				}
			} else {
				stateCount[currentState]++
			}
		}
		if detector.FinderPatternFinder_foundPatternCross(stateCount) {
			finder.HandlePossibleCenter(stateCount, i, width)
		}
		if len(finder.GetPossibleCenters()) > limit {
			return limit + 1
		}
	}
	return len(finder.GetPossibleCenters())
}
