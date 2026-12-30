package memsize

import "image"

// Image is the bytes of the pixels of img, 0 for nil; of a kind Go's image package does not have, as
// many as four bytes for each.
func Image(img image.Image) int {
	switch img := img.(type) {
	case nil:
		return 0
	case *image.RGBA:
		return Slice(img.Pix)
	case *image.NRGBA:
		return Slice(img.Pix)
	case *image.RGBA64:
		return Slice(img.Pix)
	case *image.NRGBA64:
		return Slice(img.Pix)
	case *image.Gray:
		return Slice(img.Pix)
	case *image.Gray16:
		return Slice(img.Pix)
	case *image.Alpha:
		return Slice(img.Pix)
	case *image.CMYK:
		return Slice(img.Pix)
	case *image.Paletted:
		return Slice(img.Pix) + Slice(img.Palette)
	case *image.YCbCr:
		return yCbCr(img)
	case *image.NYCbCrA:
		return yCbCr(&img.YCbCr) + Slice(img.A)
	}

	const pixel = 4

	return img.Bounds().Dx() * img.Bounds().Dy() * pixel
}

// yCbCr is the bytes of the three parts of img by their lengths: Go cuts them from one array, and the
// room past the first is the others'.
func yCbCr(img *image.YCbCr) int { return len(img.Y) + len(img.Cb) + len(img.Cr) }
