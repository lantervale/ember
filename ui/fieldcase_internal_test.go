package ui

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACaseMapTiesEachValuePositionToItsDrawnOne(t *testing.T) {
	shown, m := fieldCase("straße", "", computed.TextTransform{Case: computed.Uppercase})
	assert.Equal(t, "STRASSE", shown)
	assert.Equal(t, []int{0, 1, 2, 3, 4, 6, 7}, m.toDrawn, "after ß is after SS")
	assert.Equal(t, 4, m.valueAt(4), "before SS is before ß")
	assert.Equal(t, 5, m.valueAt(6))
	assert.Equal(t, 6, m.valueAt(7))

	shown, m = fieldCase("éte ok", "", computed.TextTransform{Case: computed.Uppercase})
	assert.Equal(t, "ÉTE OK", shown, "a combining mark keeps its letter")
	assert.Nil(t, nil, m)

	shown, _ = fieldCase("hello wORLD o'neil", "", computed.TextTransform{Case: computed.Capitalize})
	assert.Equal(t, "Hello WORLD O'neil", shown, "capitalize titles each word's first letter only")

	shown, m = fieldCase("abc", "", computed.TextTransform{Case: computed.NoTransform})
	assert.Equal(t, "abc", shown)
	assert.Nil(t, m)
}

func TestAFieldChangesCaseInItsLanguage(t *testing.T) {
	upper := computed.TextTransform{Case: computed.Uppercase}

	shown, _ := fieldCase("istanbul", "tr", upper)
	assert.Equal(t, "İSTANBUL", shown)

	shown, _ = fieldCase("ήσουν ή", "el", upper)
	assert.Equal(t, "ΗΣΟΥΝ Ή", shown, "a letter knows the word it is in")
}

// What follows a letter is a part of the field's text, not a copy of it for each letter.
func TestAnUppercaseFieldCostsItsLengthOnce(t *testing.T) {
	upper := computed.TextTransform{Case: computed.Uppercase}
	bytesFor := func(letters int) int64 {
		text := strings.Repeat("abc ", letters/4)
		cost := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				fieldCase(text, "", upper)
			}
		})

		return cost.AllocedBytesPerOp()
	}

	assert.Less(t, bytesFor(8000), 20*bytesFor(1000), "eight times the letters, and no square of them")
}

func TestAnUppercaseFieldDrawsCasedTextAndKeepsTheValueAsTyped(t *testing.T) {
	field := Input(Type("text"), styleText("text-transform: uppercase"), Value("straße"))
	d, w, in := typed(t, field)
	w.RunFrames(1)
	assert.Equal(t, "STRASSE", dom.Data(field).Shadow().Text(), "drawn cased")
	assert.Equal(t, "straße", d.Value(field), "the value as typed")
	in.AddText('x')
	w.RunFrames(2)
	assert.Equal(t, "straßex", d.Value(field))
	assert.Equal(t, "STRASSEX", dom.Data(field).Shadow().Text())
}

func TestAClickOnCasedTextPutsTheCaretWhereItFallsInTheValue(t *testing.T) {
	field := Input(Type("text"), Attr("size", "30"), styleText("text-transform: uppercase"), Value("straße"))
	d, w, in := typed(t, field)
	w.RunFrames(1)
	m := textOf(d.machine(field))
	l, ok := m.Layout.(*line)
	require.True(t, ok)
	b := d.tree.Of[field]
	after := l.xs[6] // "STRASS"
	in.SetMouse(geom.V2(d.BorderBox(field).X+b.ContentRect().X+after-b.Scroll.X,
		d.BorderBox(field).Y+d.BorderBox(field).H/2))
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	w.RunFrames(1)
	assert.Equal(t, 5, m.Editor.Caret(), "after the drawn SS is after ß")
	in.AddText('x')
	w.RunFrames(2)
	assert.Equal(t, "straßxe", d.Value(field))
}

func TestASelectionOfCasedTextSpansTheDrawnText(t *testing.T) {
	field := Input(Type("text"), Attr("size", "30"), styleText("text-transform: uppercase"), Value("straße"))
	d, w, _ := typed(t, field)
	w.RunFrames(1)
	m := textOf(d.machine(field))
	f := dom.Data(field).Style.Font
	assert.InDelta(t, d.fonts.Advance(f, "STRASSE"), m.Layout.X(6), 0.01, "the value's end is the drawn text's")
	assert.InDelta(t, d.fonts.Advance(f, "STRASS"), m.Layout.X(5), 0.01, "after ß the drawn SS's")
	start, end := m.Layout.Span(0)
	assert.Equal(t, [2]int{0, 6}, [2]int{start, end}, "spans in the value's positions")
}

func TestACapitalizedTextareaWalksItsLinesInTheValuesPositions(t *testing.T) {
	note := Textarea(Attr("rows", "4"), styleText("text-transform: capitalize"), Text("hello world\nfoo"))
	d, w, _ := typed(t, note)
	w.RunFrames(1)
	assert.Equal(t, "Hello World\nFoo", dom.Data(note).Shadow().Text())
	assert.Equal(t, "hello world\nfoo", d.Value(note))
	m := textOf(d.machine(note))
	assert.Equal(t, 1, m.Layout.Line(13), "the second line's second letter")
	start, end := m.Layout.Span(1)
	assert.Equal(t, [2]int{12, 15}, [2]int{start, end})
}
