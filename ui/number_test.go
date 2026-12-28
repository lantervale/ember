package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func (l *live) typed(s string) {
	in := l.win.Input()
	for _, r := range s {
		in.AddText(r)
	}
	l.frames(2)
}

func (l *live) shifted(k input.Key) {
	in := l.win.Input()
	in.SetKey(input.KeyLeftShift, true)
	l.key(k)
	in.SetKey(input.KeyLeftShift, false)
	l.frames(1)
}

// onEachNumber runs check on a number input and on a neutral element given
// a line of that type: what one does, the other does.
func onEachNumber(t *testing.T, check func(t *testing.T, build liner)) {
	t.Helper()
	onEachLiner(t, func(t *testing.T, build liner) {
		numbered := func(args ...ui.Arg) *ui.Node {
			given := append(
				[]ui.Arg{ui.Type("number")},
				args...,
			)

			return build(given...)
		}

		check(t, numbered)
	})
}

func TestANumberSteps(t *testing.T) {
	onEachNumber(t, func(t *testing.T, build liner) {
		n := build(
			ui.Attr("min", "0"),
			ui.Attr("max", "100"),
			ui.Attr("step", "5"),
			ui.Value("10"),
		)
		l := liveDoc(t, n)
		l.doc.Focus(n)
		l.frames(1)

		l.key(input.KeyUp)
		assert.Equal(t, "15", l.doc.Value(n), "Up steps by step")
		l.shifted(input.KeyUp)
		assert.Equal(t, "65", l.doc.Value(n), "Shift+Up steps ten steps")
		l.shifted(input.KeyUp)
		assert.Equal(t, "100", l.doc.Value(n), "held at max")
		l.key(input.KeyDown)
		assert.Equal(t, "95", l.doc.Value(n))

		in := l.win.Input()
		in.SetMouse(l.doc.BorderBox(n).Center())
		l.frames(1)
		in.AddWheel(geom.V2(0, -1))
		l.frames(2)
		assert.Equal(t, "90", l.doc.Value(n), "the wheel over a focused number steps it, down for down")
	})
}

func TestANumberSettlesInItsRangeWhenCommitted(t *testing.T) {
	onEachNumber(t, func(t *testing.T, build liner) {
		n := build(
			ui.Attr("min", "0"),
			ui.Attr("max", "100"),
			ui.Attr("step", "5"),
			ui.Value("10"),
		)
		after := html.Button(ui.Text("After"))
		l := liveDoc(t, n, after)
		l.doc.Focus(n)
		l.frames(1)

		l.key(input.KeyBackspace)
		l.key(input.KeyBackspace)
		l.typed("1000")
		l.key(input.KeyEnter)
		assert.Equal(t, "100", l.doc.Value(n), "kept within max")
		assert.Len(t, l.changes, 1)

		l.key(input.KeyBackspace)
		l.key(input.KeyBackspace)
		l.key(input.KeyBackspace)
		l.typed("12")
		l.doc.Focus(after)
		l.frames(2)
		assert.Equal(t, "10", l.doc.Value(n), "snapped to the step when the focus leaves")
		assert.Len(t, l.changes, 2)

		l.doc.Focus(n)
		l.frames(1)
		l.key(input.KeyBackspace)
		l.key(input.KeyBackspace)
		l.typed("-")
		l.key(input.KeyEnter)
		assert.Equal(t, "10", l.doc.Value(n), "what isn't a number goes back to the value")
		assert.Len(t, l.changes, 2, "and changes nothing")
	})
}

func TestANumberTakesOnlyTheCharactersOfOne(t *testing.T) {
	onEachNumber(t, func(t *testing.T, build liner) {
		n := build()
		l := liveDoc(t, n)
		l.clickAt(n)

		l.typed("1a2 b.5")

		assert.Equal(t, "12.5", l.doc.Value(n))
	})
}

func TestANumberOutOfItsBoundsIsOutOfRange(t *testing.T) {
	const sheet = ":in-range { width: 60px !important } :out-of-range { width: 80px !important }"
	onEachNumber(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("min", "0"), ui.Attr("max", "10"), ui.Value("5"))
		l := liveDocWith(t, []ui.DocumentOption{css.CSS(sheet)}, n)
		assert.InDelta(t, 60, l.doc.BorderBox(n).W, 0.01)

		l.doc.SetValue(n, "20")
		l.frames(1)
		assert.InDelta(t, 80, l.doc.BorderBox(n).W, 0.01)
	})
}

func TestAReadOnlyNumberIsNotStepped(t *testing.T) {
	onEachNumber(t, func(t *testing.T, build liner) {
		n := build(ui.Attr("readonly", ""), ui.Value("5"))
		l := liveDoc(t, n)
		l.clickAt(n)

		l.key(input.KeyUp)

		assert.Equal(t, "5", l.doc.Value(n))
	})
}
