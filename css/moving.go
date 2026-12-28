//ember:token-free
package css

import (
	"reflect"
	"strings"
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
//	var _ = writes(computed.PropClipPath, clipPathText, always)
//
//nolint:unparam // the result lets a blank variable's declaration call it
func writes(name string, write func(s *computed.Computed) string, how writeHow) bool {
	movingText[name] = write
	if how == always {
		writtenFromStyle[name] = true
	}
	return true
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

// lengthValue is l as getComputedStyle writes it, "" for a calc-size() of a
// keyword and a calculation calcValue cannot write.
func lengthValue(l computed.Length) string {
	if l.Sized && l.Kind != computed.Fixed {
		return ""
	}
	if l.Kind == computed.FitContent {
		return fitContentValue(l)
	}
	if l.Calc != (unique.Handle[computed.Calc]{}) {
		return calcValue(l.Calc.Value())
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
	case computed.Fixed, computed.FitContent:
	}
	return lengthPercentValue(l.Px, l.Percent, l.IsPercent)
}

// lengthsValue is the lengths ls, a space apart; "" where one cannot be written.
func lengthsValue(ls ...computed.Length) string {
	words := make([]string, len(ls))
	for i, l := range ls {
		words[i] = lengthValue(l)
		if words[i] == "" {
			return ""
		}
	}

	return strings.Join(words, " ")
}

func fitContentValue(l computed.Length) string {
	calculated := l.Calc != (unique.Handle[computed.Calc]{})
	if !calculated && l.Px == 0 && l.Percent == 0 {
		return kwFitContent
	}

	l.Kind = computed.Fixed
	limit := lengthValue(l)
	if limit == "" {
		return ""
	}

	return kwFitContent + "(" + limit + ")"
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
func decimal(v float32) string { return computed.Decimal(v) }
