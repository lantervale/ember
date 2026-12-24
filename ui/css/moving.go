package css

import (
	"reflect"
	"strconv"
	"unique"

	"github.com/lantervale/ember/internal/computed"
)

// movingText writes a longhand's value as getComputedStyle reads it while
// a transition or an animation moves it, from the style its element
// shows. A longhand whose field is a style.Length needs no entry: its
// type says how to write it. An entry writes "" for a value it cannot
// write, and the longhand's declared value is read instead. Each family
// of longhands adds its entries from its own file, through writes.
//
//nolint:gochecknoglobals // the longhands' writers
var movingText = map[string]func(s *computed.Computed) string{}

// writtenFromStyle are the longhands written by their movingText entry
// even while nothing moves them, as a browser writes them from their
// computed value: their value moving and still then read alike.
//
//nolint:gochecknoglobals // the longhands' writers
var writtenFromStyle = map[string]bool{}

// writeHow says when a longhand is written from its style.
type writeHow bool

const (
	// whileMoving writes it from its style while it moves, and as
	// declared while it is still.
	whileMoving writeHow = false
	// always writes it from its style, moving or still.
	always writeHow = true
)

// writes registers write as the longhand name's writer. A family's file
// calls it in the declaration of a blank variable, which runs before the
// package is used:
//
//	var _ = writes(propClipPath, clipPathText, always)
//
//nolint:unparam // the result lets a blank variable's declaration call it
func writes(name string, write func(s *computed.Computed) string, how writeHow) bool {
	movingText[name] = write
	if how == always {
		writtenFromStyle[name] = true
	}
	return true
}

// fromStyle is the value v gives the longhand name, written from the
// style it computes to, or as declared where its writer cannot write it.
func (x *ctx) fromStyle(name string, v []Component) string {
	i := orderIndex[name]
	longhands[i].prop.readAndPlace(x, v)
	write := movingText[name]
	text := write(x.c)
	if text == "" {
		return x.written(v)
	}
	return text
}

// movingByType writes a computed value while its longhand moves, by its
// type, where the type alone says how: a length as getComputedStyle writes
// one.
//
//nolint:gochecknoglobals // the writers by type
var movingByType = map[reflect.Type]func(value any) string{
	reflect.TypeFor[computed.Length](): func(value any) string {
		l, _ := value.(computed.Length)
		return lengthValue(l)
	},
}

// lengthValue is l as getComputedStyle writes it, "" for a math
// function over percentages and a calc-size() of a keyword.
func lengthValue(l computed.Length) string {
	if l.Calc != (unique.Handle[computed.Calc]{}) || l.Sized && l.Kind != computed.Fixed {
		return ""
	}
	switch l.Kind {
	case computed.Auto:
		return kwAuto
	case computed.MinContent:
		return kwMinContent
	case computed.MaxContent:
		return kwMaxContent
	case computed.None:
		return kwNone
	case computed.Stretch:
		return kwStretch
	case computed.Fr:
		return decimal(l.Px) + "fr"
	case computed.FitContent:
		return fitContentValue(l)
	case computed.Fixed:
	}
	return lengthPercentValue(l.Px, l.Percent, l.IsPercent)
}

func fitContentValue(l computed.Length) string {
	if l.Px == 0 && l.Percent == 0 {
		return kwFitContent
	}
	limit := lengthPercentValue(l.Px, l.Percent, l.IsPercent)
	return "fit-content(" + limit + ")"
}

// lengthPercentValue is px plus percent%, the percentage written when
// isPercent.
func lengthPercentValue(px, percent float32, isPercent bool) string {
	switch {
	case !isPercent:
		return decimal(px) + "px"
	case px == 0:
		return decimal(percent) + "%"
	case px < 0:
		return "calc(" + decimal(percent) + "% - " + decimal(-px) + "px)"
	}
	return "calc(" + decimal(percent) + "% + " + decimal(px) + "px)"
}

// decimal writes v as Chrome writes a computed number: six significant
// digits, an exponent past them, and no negative zero.
func decimal(v float32) string {
	if v == 0 {
		v = 0
	}
	return strconv.FormatFloat(float64(v), 'g', 6, 64)
}
