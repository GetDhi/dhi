package assets

import (
	"image"
	"image/color"
	"net/url"
	"testing"
)

func TestParseTransformRequestWithPreset(t *testing.T) {
	req, err := ParseTransformRequest(url.Values{
		"preset": []string{"card"},
	})
	if err != nil {
		t.Fatalf("parse transform request: %v", err)
	}
	if req.Width != 640 {
		t.Fatalf("expected preset width 640, got %d", req.Width)
	}
	if !req.Enabled() {
		t.Fatal("expected transform request to be enabled")
	}
}

func TestParseTransformRequestRejectsOversizedWidth(t *testing.T) {
	_, err := ParseTransformRequest(url.Values{
		"width": []string{"5000"},
	})
	if err == nil {
		t.Fatal("expected oversized width error")
	}
}

func TestResizeBilinearProducesExpectedDimensions(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	src.SetNRGBA(0, 1, color.NRGBA{B: 255, A: 255})
	src.SetNRGBA(1, 1, color.NRGBA{R: 255, G: 255, A: 255})

	resized := resizeBilinear(src, 8, 6)
	if resized.Bounds().Dx() != 8 || resized.Bounds().Dy() != 6 {
		t.Fatalf("expected 8x6 image, got %dx%d", resized.Bounds().Dx(), resized.Bounds().Dy())
	}
}
