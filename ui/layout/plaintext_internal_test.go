package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func plaintext(w float32, edits ...func(*computed.Computed)) func(*computed.Computed) {
	return func(st *computed.Computed) {
		width(w)(st)
		st.Bidi = computed.BidiPlaintext
		st.WhiteSpace = computed.PreLine
		for _, edit := range edits {
			edit(st)
		}
	}
}

func TestEachParagraphOfPlaintextStartsOnTheSideOfItsOwnDirection(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name    string
		content string
		align   computed.TextAlign
		want    []float32
	}{
		{
			name:    "left to right, then right to left",
			content: "ab\nאבג",
			align:   computed.Start,
			want:    []float32{0, 70},
		},
		{
			name:    "right to left, then left to right",
			content: "אבג\nab",
			align:   computed.Start,
			want:    []float32{70, 0},
		},
		{
			name:    "ends",
			content: "ab\nאבג",
			align:   computed.End,
			want:    []float32{80, 0},
		},
		{
			name:    "a wrapped line keeps its paragraph's",
			content: "ab\nאבגד abcdef",
			align:   computed.Start,
			want:    []float32{0, 60, 40},
		},
		{
			name:    "a line separator starts no paragraph",
			content: "אבג\u2028ab",
			align:   computed.Start,
			want:    []float32{70, 80},
		},
		{
			name:    "a paragraph separator starts one",
			content: "אבג\u2029ab",
			align:   computed.Start,
			want:    []float32{70, 0},
		},
	} {
		content := text(c.content)
		p := el(dom.P, plaintext(100, func(st *computed.Computed) { st.TextAlign = c.align }), content)

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, lineStarts(tr, content), c.name)
	}
}

func TestALineTooLongForItsBoxOverflowsTheEndOfItsOwnParagraph(t *testing.T) {
	t.Parallel()
	content := text("ab\nאבגדהוז")
	p := el(dom.P, plaintext(50), content)

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, []float32{0, -20}, lineStarts(tr, content))
}

func TestKeptSpacesEndingALineStandAtTheirOwnParagraphsEnd(t *testing.T) {
	t.Parallel()
	last := text("אב  ")
	kept := func(st *computed.Computed) { st.WhiteSpace = computed.BreakSpaces }
	p := el(dom.P, plaintext(100, kept), text("ab\n"), last)

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, []float32{60}, lineStarts(tr, last), "the spaces on the left of the letters")
}
