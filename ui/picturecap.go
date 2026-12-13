package ui

import (
	"bytes"
	"errors"
	"fmt"
	"image"
)

// The largest picture a Document decodes, as svg.MaxSide and
// svg.MaxPixels hold a drawing of shapes: a few bytes may declare a
// picture of gigabytes, so the size it declares is read first.
const (
	maxPictureSide   = 16384
	maxPicturePixels = 1 << 25
)

// errTooLarge is why a picture over the largest is refused.
var errTooLarge = errors.New("the picture is larger than 16384 pixels a side or 32 megapixels")

// oversized is errTooLarge, with the size, when the picture data holds
// declares more than the largest; nil when it does not, or when its
// size cannot be read, which decoding it then says.
func oversized(data []byte) error {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	read := err == nil
	if read && !fits(config.Width, config.Height) {
		return fmt.Errorf("%w: it is %d×%d", errTooLarge, config.Width, config.Height)
	}
	return nil
}

// fits reports whether a picture of w×h pixels is within the largest.
func fits(w, h int) bool {
	return w <= maxPictureSide && h <= maxPictureSide && w*h <= maxPicturePixels
}
