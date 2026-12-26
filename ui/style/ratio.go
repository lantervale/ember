package style

import "github.com/lantervale/ember/internal/computed"

// Ratio is what AspectRatio takes: a width over a height. RatioOf and RatioOrOwn make
// one; the zero value is RatioAuto.
type Ratio = computed.Ratio

// RatioAuto leaves an element its own ratio, that of a picture, or none.
//
//nolint:gochecknoglobals // a constant of a struct type
var RatioAuto = Ratio{}

// RatioOf is width over height, numbers of 0 or more: RatioOf(16, 9).
func RatioOf(width, height float32) Ratio {
	return Ratio{
		W: width,
		H: height,
	}
}

// RatioOrOwn is RatioOf for an element with no ratio of its own, as a picture not
// loaded yet; a picture keeps its own.
func RatioOrOwn(width, height float32) Ratio {
	return Ratio{
		W:    width,
		H:    height,
		Auto: true,
	}
}

// RatioValue is what AspectRatio is given: a Ratio, a keyword of the cascade, or a late
// value.
type RatioValue interface {
	Ratio | Keyword | *Late[Ratio]
}

// AspectRatio is the width of an element over its height, which gives it the one of the
// two its Width, its Height and its place leave open.
func AspectRatio[V RatioValue](value V) Declaration {
	return declare[Ratio](computed.PropAspectRatio, value)
}
