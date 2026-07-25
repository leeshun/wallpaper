package resize

import (
	"image"
	"testing"
)

func TestFitToSize(t *testing.T) {
	tests := []struct {
		name       string
		srcW       int
		srcH       int
		dstW       int
		dstH       int
		expectErr  bool
	}{
		{"square to wide", 1000, 1000, 2796, 1290, false},
		{"wide to wide", 2000, 1000, 2796, 1290, false},
		{"tall to wide", 1000, 2000, 2796, 1290, false},
		{"zero target width", 1000, 1000, 0, 1290, true},
		{"zero target height", 1000, 1000, 2796, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := image.NewRGBA(image.Rect(0, 0, tt.srcW, tt.srcH))
			dst, err := FitToSize(src, tt.dstW, tt.dstH)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			bounds := dst.Bounds()
			if bounds.Dx() != tt.dstW || bounds.Dy() != tt.dstH {
				t.Fatalf("expected size %dx%d, got %dx%d", tt.dstW, tt.dstH, bounds.Dx(), bounds.Dy())
			}
		})
	}
}
