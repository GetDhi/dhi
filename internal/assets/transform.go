package assets

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultJPEGQuality = 82
	maxTransformWidth  = 2400
)

type TransformPreset struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Width int    `json:"width"`
}

type TransformRequest struct {
	Preset  string
	Width   int
	Format  string
	Quality int
}

type VariantAsset struct {
	Filename     string
	AbsolutePath string
	ContentType  string
	Transformed  bool
}

type assetSource struct {
	Filename     string
	StoragePath  string
	AbsolutePath string
	ContentType  string
	Width        int
	Height       int
}

var transformPresets = []TransformPreset{
	{Key: "thumb", Label: "Thumb", Width: 320},
	{Key: "card", Label: "Card", Width: 640},
	{Key: "detail", Label: "Detail", Width: 1280},
	{Key: "hero", Label: "Hero", Width: 1920},
}

func TransformPresets() []TransformPreset {
	out := make([]TransformPreset, len(transformPresets))
	copy(out, transformPresets)
	return out
}

func ParseTransformRequest(values url.Values) (TransformRequest, error) {
	var req TransformRequest

	req.Preset = strings.TrimSpace(strings.ToLower(values.Get("preset")))
	if req.Preset != "" && presetWidth(req.Preset) == 0 {
		return TransformRequest{}, fmt.Errorf("unknown image preset %q", req.Preset)
	}

	widthValue := strings.TrimSpace(values.Get("width"))
	if widthValue != "" {
		width, err := strconv.Atoi(widthValue)
		if err != nil || width <= 0 {
			return TransformRequest{}, errors.New("width must be a positive integer")
		}
		if width > maxTransformWidth {
			return TransformRequest{}, fmt.Errorf("width must not exceed %d", maxTransformWidth)
		}
		req.Width = width
	} else {
		req.Width = presetWidth(req.Preset)
	}

	req.Format = normalizeTransformFormat(values.Get("format"))
	if req.Format != "" && req.Format != "original" && req.Format != "jpeg" && req.Format != "png" {
		return TransformRequest{}, fmt.Errorf("unsupported image format %q", values.Get("format"))
	}

	qualityValue := strings.TrimSpace(values.Get("quality"))
	req.Quality = defaultJPEGQuality
	if qualityValue != "" {
		quality, err := strconv.Atoi(qualityValue)
		if err != nil || quality < 40 || quality > 95 {
			return TransformRequest{}, errors.New("quality must be between 40 and 95")
		}
		req.Quality = quality
	}

	if !req.Enabled() {
		return TransformRequest{}, nil
	}

	return req, nil
}

func (r TransformRequest) Enabled() bool {
	return r.Width > 0 || r.Format != ""
}

func (r TransformRequest) URLQuery() string {
	if !r.Enabled() {
		return ""
	}

	values := url.Values{}
	if r.Preset != "" {
		values.Set("preset", r.Preset)
	}
	if r.Width > 0 {
		values.Set("width", strconv.Itoa(r.Width))
	}
	if r.Format != "" && r.Format != "original" {
		values.Set("format", r.Format)
	}
	if r.Quality != 0 && r.Quality != defaultJPEGQuality && r.Format == "jpeg" {
		values.Set("quality", strconv.Itoa(r.Quality))
	}
	return values.Encode()
}

func (s *Service) ResolveVariant(ctx context.Context, spaceSlug, assetID string, req TransformRequest) (VariantAsset, error) {
	source, err := s.sourceDetails(ctx, spaceSlug, assetID)
	if err != nil {
		return VariantAsset{}, err
	}

	result := VariantAsset{
		Filename:     source.Filename,
		AbsolutePath: source.AbsolutePath,
		ContentType:  source.ContentType,
		Transformed:  false,
	}
	if !req.Enabled() || !canTransformContentType(source.ContentType) {
		return result, nil
	}

	outputFormat := normalizeOutputFormat(req.Format, source.ContentType)
	targetWidth := req.Width
	if targetWidth == 0 || (source.Width > 0 && targetWidth >= source.Width && outputFormat == sourceTransformFormat(source.ContentType)) {
		if outputFormat == sourceTransformFormat(source.ContentType) {
			return result, nil
		}
	}

	cachePath := s.variantCachePath(spaceSlug, assetID, source.StoragePath, req, outputFormat)
	if _, err := os.Stat(cachePath); err == nil {
		return VariantAsset{
			Filename:     source.Filename,
			AbsolutePath: cachePath,
			ContentType:  contentTypeForFormat(outputFormat),
			Transformed:  true,
		}, nil
	}

	img, err := decodeImageFile(source.AbsolutePath)
	if err != nil {
		return VariantAsset{}, err
	}

	bounds := img.Bounds()
	if bounds.Dx() == 0 || bounds.Dy() == 0 {
		return result, nil
	}

	if targetWidth <= 0 || targetWidth > bounds.Dx() {
		targetWidth = bounds.Dx()
	}
	targetHeight := int(math.Round(float64(bounds.Dy()) * float64(targetWidth) / float64(bounds.Dx())))
	if targetHeight < 1 {
		targetHeight = 1
	}

	if targetWidth == bounds.Dx() && targetHeight == bounds.Dy() && outputFormat == sourceTransformFormat(source.ContentType) {
		return result, nil
	}

	resized := resizeBilinear(img, targetWidth, targetHeight)
	if err := writeVariant(cachePath, resized, outputFormat, req.Quality); err != nil {
		return VariantAsset{}, err
	}

	return VariantAsset{
		Filename:     source.Filename,
		AbsolutePath: cachePath,
		ContentType:  contentTypeForFormat(outputFormat),
		Transformed:  true,
	}, nil
}

func (s *Service) sourceDetails(ctx context.Context, spaceSlug, assetID string) (assetSource, error) {
	var (
		source      assetSource
		widthValue  sql.NullInt64
		heightValue sql.NullInt64
	)

	err := s.db.QueryRowContext(ctx, `
SELECT a.filename, a.storage_path, a.content_type, a.width, a.height
FROM assets a
JOIN spaces s ON s.id = a.space_id
WHERE s.slug = $1 AND a.id = $2;
`, spaceSlug, assetID).Scan(&source.Filename, &source.StoragePath, &source.ContentType, &widthValue, &heightValue)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return assetSource{}, ErrNotFound
		}
		return assetSource{}, fmt.Errorf("lookup asset source: %w", err)
	}

	if widthValue.Valid {
		source.Width = int(widthValue.Int64)
	}
	if heightValue.Valid {
		source.Height = int(heightValue.Int64)
	}
	source.AbsolutePath = filepath.Join(s.config.LocalDir, source.StoragePath)
	return source, nil
}

func (s *Service) variantCachePath(spaceSlug, assetID, storagePath string, req TransformRequest, outputFormat string) string {
	hash := sha256.Sum256([]byte(strings.Join([]string{
		storagePath,
		req.URLQuery(),
		outputFormat,
		"v1",
	}, "|")))
	key := hex.EncodeToString(hash[:])[:20]
	ext := outputFormat
	if ext == "jpeg" {
		ext = "jpg"
	}
	return filepath.Join(s.config.LocalDir, "_variants", spaceSlug, assetID, key+"."+ext)
}

func presetWidth(key string) int {
	for _, preset := range transformPresets {
		if preset.Key == key {
			return preset.Width
		}
	}
	return 0
}

func normalizeTransformFormat(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "original":
		return strings.TrimSpace(strings.ToLower(value))
	case "jpg", "jpeg":
		return "jpeg"
	case "png":
		return "png"
	default:
		return strings.TrimSpace(strings.ToLower(value))
	}
}

func normalizeOutputFormat(requested, sourceContentType string) string {
	format := normalizeTransformFormat(requested)
	if format == "" || format == "original" {
		return sourceTransformFormat(sourceContentType)
	}
	return format
}

func sourceTransformFormat(contentType string) string {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/png":
		return "png"
	default:
		return "jpeg"
	}
}

func contentTypeForFormat(format string) string {
	switch format {
	case "png":
		return "image/png"
	default:
		return "image/jpeg"
	}
}

func canTransformContentType(contentType string) bool {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/jpeg", "image/jpg", "image/png":
		return true
	default:
		return false
	}
}

func decodeImageFile(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image for transform: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode image for transform: %w", err)
	}
	return img, nil
}

func writeVariant(path string, img *image.NRGBA, format string, quality int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create transform directory: %w", err)
	}

	temp, err := os.CreateTemp(filepath.Dir(path), "variant-*")
	if err != nil {
		return fmt.Errorf("create transform temp file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	switch format {
	case "png":
		if err := png.Encode(temp, img); err != nil {
			temp.Close()
			return fmt.Errorf("encode png transform: %w", err)
		}
	default:
		if err := jpeg.Encode(temp, flattenForJPEG(img), &jpeg.Options{Quality: quality}); err != nil {
			temp.Close()
			return fmt.Errorf("encode jpeg transform: %w", err)
		}
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("close transform temp file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("store transform variant: %w", err)
	}
	return nil
}

func flattenForJPEG(img *image.NRGBA) *image.RGBA {
	bounds := img.Bounds()
	out := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			alpha := float64(c.A) / 255.0
			r := uint8(math.Round((float64(c.R) * alpha) + (255 * (1 - alpha))))
			g := uint8(math.Round((float64(c.G) * alpha) + (255 * (1 - alpha))))
			b := uint8(math.Round((float64(c.B) * alpha) + (255 * (1 - alpha))))
			out.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return out
}

func resizeBilinear(src image.Image, width, height int) *image.NRGBA {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	srcBounds := src.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))

	if srcWidth == width && srcHeight == height {
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				dst.SetNRGBA(x, y, color.NRGBAModel.Convert(src.At(srcBounds.Min.X+x, srcBounds.Min.Y+y)).(color.NRGBA))
			}
		}
		return dst
	}

	scaleX := float64(srcWidth) / float64(width)
	scaleY := float64(srcHeight) / float64(height)

	for y := 0; y < height; y++ {
		sy := (float64(y)+0.5)*scaleY - 0.5
		y0 := int(math.Floor(sy))
		y1 := y0 + 1
		wy := sy - float64(y0)
		if y0 < 0 {
			y0 = 0
		}
		if y1 >= srcHeight {
			y1 = srcHeight - 1
		}

		for x := 0; x < width; x++ {
			sx := (float64(x)+0.5)*scaleX - 0.5
			x0 := int(math.Floor(sx))
			x1 := x0 + 1
			wx := sx - float64(x0)
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= srcWidth {
				x1 = srcWidth - 1
			}

			c00 := color.NRGBAModel.Convert(src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y0)).(color.NRGBA)
			c10 := color.NRGBAModel.Convert(src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y0)).(color.NRGBA)
			c01 := color.NRGBAModel.Convert(src.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y1)).(color.NRGBA)
			c11 := color.NRGBAModel.Convert(src.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y1)).(color.NRGBA)

			dst.SetNRGBA(x, y, color.NRGBA{
				R: interpolateChannel(c00.R, c10.R, c01.R, c11.R, wx, wy),
				G: interpolateChannel(c00.G, c10.G, c01.G, c11.G, wx, wy),
				B: interpolateChannel(c00.B, c10.B, c01.B, c11.B, wx, wy),
				A: interpolateChannel(c00.A, c10.A, c01.A, c11.A, wx, wy),
			})
		}
	}

	return dst
}

func interpolateChannel(c00, c10, c01, c11 uint8, wx, wy float64) uint8 {
	top := float64(c00)*(1-wx) + float64(c10)*wx
	bottom := float64(c01)*(1-wx) + float64(c11)*wx
	return uint8(math.Round(top*(1-wy) + bottom*wy))
}
