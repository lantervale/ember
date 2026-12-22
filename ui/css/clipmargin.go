package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const propClipMargin = "overflow-clip-margin"

//nolint:gochecknoglobals // overflow-clip-margin's boxes
var clipBoxes = map[string]computed.ClipBox{
	kwPaddingBox: computed.ClipFromPadding,
	kwContentBox: computed.ClipFromContent,
	kwBorderBox:  computed.ClipFromBorder,
}

// clipMarginParts are the box and the length of an overflow-clip-margin:
// either or both, in either order, the length any but a percentage.
func clipMarginParts(v []Component) (*Component, *Component, error) {
	v = items(v)
	bad := fmt.Errorf("overflow-clip-margin takes a visual box, a length or both, found %q", join(v))
	if len(v) < 1 || len(v) > 2 {
		return nil, nil, bad
	}

	var box, length *Component
	for i := range v {
		c := &v[i]
		_, isBox := clipBoxes[strings.ToLower(c.Text)]
		switch {
		case c.Kind == Ident && isBox && box == nil:
			box = c
		case c.Kind != Ident && length == nil && dimTerm(0)(*c) == nil:
			length = c
		default:
			return nil, nil, bad
		}
	}
	return box, length, nil
}

func checkClipMargin(v []Component) error {
	_, _, err := clipMarginParts(v)
	return err
}

// clipMarginWords is an overflow-clip-margin as Chrome writes it, of its
// box's word and its length's text: the box first, padding-box left out
// before its length, a zero length left out after another box.
func clipMarginWords(box string, length string, zero bool) string {
	switch {
	case box == "" || box == kwPaddingBox:
		if length == "" {
			return zeroPx
		}
		return length
	case length == "" || zero:
		return box
	}
	return box + " " + length
}

// specifiedClipMargin is a valid overflow-clip-margin as Chrome writes a
// specified one.
func specifiedClipMargin(v []Component) string {
	box, length, err := clipMarginParts(v)
	if err != nil {
		return specifiedWords(v)
	}

	boxWord := ""
	if box != nil {
		boxWord = strings.ToLower(box.Text)
	}
	lengthText := ""
	zero := false
	if length != nil {
		lengthText = specifiedComponent(propClipMargin, *length)
		zero = (length.Kind == Number || length.Kind == Dimension) && length.Num == 0
	}
	return clipMarginWords(boxWord, lengthText, zero)
}

func clipMarginProp() prop {
	get := func(c *computed.Computed) *computed.ClipMargin { return &c.ClipMargin }
	set := func(x *ctx, v []Component) computed.ClipMargin {
		var margin computed.ClipMargin
		box, length, _ := clipMarginParts(v)
		if box != nil {
			margin.Box = clipBoxes[strings.ToLower(box.Text)]
		}
		if length != nil {
			margin.Px = x.length(*length).Px
		}
		return margin
	}
	return field(get, set, flips[computed.ClipMargin]())
}

// clipMarginText is overflow-clip-margin as getComputedStyle writes it.
func clipMarginText(s *computed.Computed) string {
	margin := s.ClipMargin
	boxWord := ""
	for word, box := range clipBoxes {
		if box == margin.Box {
			boxWord = word
		}
	}
	return clipMarginWords(boxWord, pixels(float64(margin.Px)), margin.Px == 0)
}

var _ = writes(propClipMargin, clipMarginText, always)
