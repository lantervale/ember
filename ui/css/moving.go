package css

import (
	"math"
	"strconv"
	"unique"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// movingText writes a longhand's value as getComputedStyle reads it while
// a transition or an animation moves it, from the style its element
// shows. A longhand whose field is a style.Length needs no entry: its
// type says how to write it. An entry writes "" for a value it cannot
// write, and the longhand's declared value is read instead. Each family
// of longhands adds its entries from its own file, through writes.
//
//nolint:gochecknoglobals // the longhands' writers
var movingText = map[string]func(s *style.Computed) string{}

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
func writes(name string, write func(s *style.Computed) string, how writeHow) bool {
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
	longhands[i].prop.set(x, v)
	write := movingText[name]
	text := write(x.c)
	if text == "" {
		return x.written(v)
	}
	return text
}

// textOf is how to write the field get reads, nil where its type alone
// does not say.
func textOf[T any](get func(*style.Computed) *T) func(s *style.Computed) string {
	var probe style.Computed
	if _, ok := any(get(&probe)).(*style.Length); !ok {
		return nil
	}
	return func(s *style.Computed) string {
		l, _ := any(get(s)).(*style.Length)
		return lengthValue(*l)
	}
}

// moved writes into out the value of each of names a transition or an
// animation of n moves.
func (t *Transitions) moved(n *dom.Node, names []string, out map[string]cascadedValue) {
	for _, name := range names {
		text, ok := t.movingValue(n, name)
		if ok {
			out[name] = cascadedValue{text: text, declared: true}
		}
	}
}

// movingValue is the value of the longhand name on n while a transition
// or an animation moves it, false while none does or it cannot be
// written.
func (t *Transitions) movingValue(n *dom.Node, name string) (string, bool) {
	i, ok := orderIndex[name]
	if !ok || !t.moving(n, i) {
		return "", false
	}
	write := movingText[name]
	if write == nil {
		write = longhands[i].prop.anim.text
	}
	if write == nil {
		return "", false
	}
	shown := dom.Data(n).Shown
	if shown == nil {
		shown = dom.Data(n).Style
	}
	text := write(shown)
	return text, text != ""
}

// moving reports whether a transition or an animation of n moves the
// longhand at place i of longhands.
func (t *Transitions) moving(n *dom.Node, i int) bool {
	if t.animated(n, i) {
		return true
	}
	a := t.nodes[n]
	return a != nil && a.runs[i] != nil
}

// lengthValue is l as getComputedStyle writes it, "" for a math
// function over percentages and a calc-size() of a keyword.
func lengthValue(l style.Length) string {
	if l.Calc != (unique.Handle[style.Calc]{}) || l.Sized && l.Kind != style.Fixed {
		return ""
	}
	switch l.Kind {
	case style.Auto:
		return kwAuto
	case style.MinContent:
		return kwMinContent
	case style.MaxContent:
		return kwMaxContent
	case style.None:
		return kwNone
	case style.Stretch:
		return kwStretch
	case style.Fr:
		return decimal(l.Px) + "fr"
	case style.FitContent:
		return fitContentValue(l)
	case style.Fixed:
	}
	return lengthPercentValue(l.Px, l.Percent, l.IsPercent)
}

func fitContentValue(l style.Length) string {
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

func decimal(v float32) string {
	settled := sixDigits(float64(v))
	if settled == 0 {
		return "0"
	}
	return strconv.FormatFloat(settled, 'f', -1, 64)
}

// sixDigits is v rounded to six significant digits, as Chrome writes a
// number: what float arithmetic leaves of an interpolation, 3.9999998
// for 4, settles.
func sixDigits(v float64) float64 {
	if v == 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return v
	}
	magnitude := math.Floor(math.Log10(math.Abs(v)))
	scale := math.Pow(10, 5-magnitude)

	return math.Round(v*scale) / scale
}
