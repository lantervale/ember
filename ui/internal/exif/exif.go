// Package exif reads the orientation a picture's EXIF metadata gives it
// (tag 0x0112) and turns a decoded picture upright by it, as a browser
// shows a photograph under image-orientation: from-image, its default:
// in a JPEG's APP1 segment, a PNG's eXIf chunk before its pixels and a
// WebP's EXIF chunk.
package exif

import (
	"encoding/binary"
	"image"
	"image/draw"
)

// Upright is the orientation of a picture shown as stored.
const Upright = 1

// Orientation is the EXIF orientation data carries, 1 to 8; Upright
// when it carries none, or one that can't be read.
func Orientation(data []byte) int {
	var tiff []byte
	switch {
	case len(data) >= 2 && data[0] == 0xff && data[1] == 0xd8:
		tiff = jpegExif(data)
	case len(data) >= 8 && string(data[:8]) == pngSignature:
		tiff = pngExif(data)
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		tiff = webpExif(data)
	}
	if tiff == nil {
		return Upright
	}

	return orientationIn(tiff)
}

// exifHeader opens a JPEG's EXIF segment before its TIFF data; a WebP
// chunk may open with it too.
const exifHeader = "Exif\x00\x00"

// jpegExif is the TIFF data of the first APP1 EXIF segment of a JPEG,
// nil when it has none before its pixels.
func jpegExif(data []byte) []byte {
	at := 2
	for at+4 <= len(data) && data[at] == 0xff {
		marker := data[at+1]
		if marker == 0xd8 || marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			// a marker alone, no segment
			at += 2
			continue
		}
		length := int(binary.BigEndian.Uint16(data[at+2:]))
		end := at + 2 + length
		if length < 2 || end > len(data) {
			return nil
		}
		segment := data[at+4 : end]
		switch {
		case marker == 0xda:
			// the pixels start: nothing after them is read
			return nil
		case marker == 0xe1 && len(segment) > len(exifHeader) && string(segment[:len(exifHeader)]) == exifHeader:
			return segment[len(exifHeader):]
		}
		at = end
	}

	return nil
}

const pngSignature = "\x89PNG\r\n\x1a\n"

// pngExif is the data of a PNG's eXIf chunk before its first IDAT, nil
// when it has none there: metadata after the pixels is ignored, as the
// CSS Images specification asks.
func pngExif(data []byte) []byte {
	at := len(pngSignature)
	for at+8 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[at:]))
		kind := string(data[at+4 : at+8])
		start := at + 8
		end := start + length
		if length < 0 || end > len(data) {
			return nil
		}
		switch kind {
		case "IDAT", "IEND":
			return nil
		case "eXIf":
			return data[start:end]
		}
		at = end + 4 // the chunk's CRC
	}

	return nil
}

// webpExif is the data of a WebP's EXIF chunk, its header stripped where
// it has one, nil when it has no such chunk.
func webpExif(data []byte) []byte {
	at := 12
	for at+8 <= len(data) {
		kind := string(data[at : at+4])
		length := int(binary.LittleEndian.Uint32(data[at+4:]))
		start := at + 8
		end := start + length
		if length < 0 || end > len(data) {
			return nil
		}
		if kind == "EXIF" {
			chunk := data[start:end]
			if len(chunk) >= len(exifHeader) && string(chunk[:len(exifHeader)]) == exifHeader {
				chunk = chunk[len(exifHeader):]
			}
			return chunk
		}
		at = end + length%2 // chunks are padded to an even length
	}

	return nil
}

// orientationTag is the TIFF tag of the orientation, a SHORT.
const (
	orientationTag = 0x0112
	entrySize      = 12
)

// orientationIn is the orientation tiff's first directory gives, Upright
// when it gives none or one out of range.
func orientationIn(tiff []byte) int {
	if len(tiff) < 8 {
		return Upright
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return Upright
	}
	if order.Uint16(tiff[2:]) != 42 {
		return Upright
	}
	first := int(order.Uint32(tiff[4:]))
	if first < 0 || first+2 > len(tiff) {
		return Upright
	}
	entries := int(order.Uint16(tiff[first:]))
	for i := range entries {
		at := first + 2 + i*entrySize
		if at+entrySize > len(tiff) {
			return Upright
		}
		if order.Uint16(tiff[at:]) != orientationTag {
			continue
		}
		value := int(order.Uint16(tiff[at+8:]))
		if value < Upright || value > 8 {
			return Upright
		}
		return value
	}

	return Upright
}

// Stored is the orientation that turns a picture shown upright by
// orientation back to its pixels as stored: a quarter turn the other way,
// any other its own.
func Stored(orientation int) int {
	switch orientation {
	case 6:
		return 8
	case 8:
		return 6
	}

	return orientation
}

// Swaps reports an orientation shown with the picture's width and height
// swapped: a quarter turn, or a transposition.
func Swaps(orientation int) bool { return orientation >= 5 && orientation <= 8 }

// Turn is img shown upright by its EXIF orientation: img itself when
// upright, or for an orientation out of range.
func Turn(img image.Image, orientation int) image.Image {
	if orientation <= Upright || orientation > 8 {
		return img
	}
	bounds := img.Bounds()
	src := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(src, src.Bounds(), img, bounds.Min, draw.Src)

	w, h := src.Rect.Dx(), src.Rect.Dy()
	outW, outH := w, h
	if Swaps(orientation) {
		outW, outH = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, outW, outH))
	for y := range h {
		for x := range w {
			dx, dy := turned(orientation, x, y, w, h)
			from := src.PixOffset(x, y)
			to := dst.PixOffset(dx, dy)
			copy(dst.Pix[to:to+4], src.Pix[from:from+4])
		}
	}

	return dst
}

// turned is where the stored pixel x, y of a w by h picture lands when
// the picture is shown upright by orientation.
func turned(orientation, x, y, w, h int) (int, int) {
	switch orientation {
	case 2: // mirrored
		return w - 1 - x, y
	case 3: // upside down
		return w - 1 - x, h - 1 - y
	case 4: // flipped
		return x, h - 1 - y
	case 5: // transposed
		return y, x
	case 6: // its top on the right: a quarter turn clockwise
		return h - 1 - y, x
	case 7: // transversed
		return h - 1 - y, w - 1 - x
	case 8: // its top on the left: a quarter turn anticlockwise
		return y, w - 1 - x
	}

	return x, y
}
