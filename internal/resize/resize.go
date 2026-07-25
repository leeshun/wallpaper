package resize

import (
	"fmt"
	"image"
	"image/draw"

	"github.com/nfnt/resize"
)

// FitToSize 按比例缩放 src，使短边填满目标尺寸，然后居中裁剪出目标区域。
func FitToSize(src image.Image, width, height int) (image.Image, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid target size: %dx%d", width, height)
	}

	bounds := src.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	if sw <= 0 || sh <= 0 {
		return nil, fmt.Errorf("source image has zero size")
	}

	targetRatio := float64(width) / float64(height)
	srcRatio := float64(sw) / float64(sh)

	var scaled image.Image
	if srcRatio > targetRatio {
		// 源图更宽，按目标高度缩放，左右会被裁剪
		scaled = resize.Resize(0, uint(height), src, resize.MitchellNetravali)
	} else {
		// 源图更高或比例相同，按目标宽度缩放，上下会被裁剪
		scaled = resize.Resize(uint(width), 0, src, resize.MitchellNetravali)
	}

	// 居中裁剪
	scaledBounds := scaled.Bounds()
	x0 := (scaledBounds.Dx() - width) / 2
	y0 := (scaledBounds.Dy() - height) / 2
	rect := image.Rect(x0, y0, x0+width, y0+height)

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Bounds(), scaled, rect.Min, draw.Src)

	return dst, nil
}
