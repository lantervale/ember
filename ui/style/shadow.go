package style

import "github.com/lantervale/ember/internal/values"

// Shadow is one shadow of a box or of a text: how far it is moved across and down,
// how blurred it is, how much larger than the box, and its colour. A distance left
// out is 0; a colour left out is Transparent, which draws nothing.
type Shadow struct {
	X, Y, Blur, Spread Size
	Color              AnyColor
	// Inset draws the shadow inside the box. A text takes neither it nor Spread.
	Inset bool
}

// NoShadow is a box or a text without a shadow.
//
//nolint:gochecknoglobals // a constant of a slice type
var NoShadow []Shadow

// ShadowsValue is what a shadow property is given: a Shadow, several, the first on
// top, a keyword of the cascade, or a late value.
type ShadowsValue interface {
	Shadow | []Shadow | Keyword | *Late[[]Shadow]
}

// BoxShadow is the shadows of an element's box.
//
//go:noinline
func BoxShadow[V ShadowsValue](value V) Declaration {
	return declareShadows("box-shadow", value)
}

// TextShadow is the shadows of an element's text, which what it holds inherits.
//
//go:noinline
func TextShadow[V ShadowsValue](value V) Declaration {
	return declareShadows("text-shadow", value)
}

//go:noinline
func declareShadows(name string, value any) Declaration {
	if one, alone := value.(Shadow); alone {
		value = []Shadow{one}
	}

	return declareFrom(name, value, specifiedShadows)
}

// specifiedShadows is shadows as a text gives them, nil for none.
func specifiedShadows(shadows []Shadow) []values.Shadow {
	if len(shadows) == 0 {
		return nil
	}

	specified := make([]values.Shadow, len(shadows))
	for i, s := range shadows {
		specified[i] = values.Shadow{
			Lengths: s.lengths(),
			Colour:  s.Color,
			Inset:   s.Inset,
		}
	}

	return specified
}

// lengths are the distances of s in the order of a text, without the last ones left
// out.
func (s Shadow) lengths() []Size {
	lengths := []Size{orZero(s.X), orZero(s.Y)}
	switch {
	case s.Spread != Auto:
		return append(lengths, orZero(s.Blur), s.Spread)
	case s.Blur != Auto:
		return append(lengths, s.Blur)
	default:
		return lengths
	}
}

// orZero is size, 0 where it was left out.
func orZero(size Size) Size {
	if size == Auto {
		return Px(0)
	}

	return size
}
