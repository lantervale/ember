package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// ElementRead is an element whose declarations are read back once its style is
// worked out: what the inspector writes a value from and what a try tactic turns
// one on. It answers a reader as the element does, and says what its style, its
// longhands and its document give.
type ElementRead struct {
	Answers
	on *ctx
}

func readOf(x *ctx) ElementRead { return ElementRead{Answers: x, on: x} }

// Style is the element's, which place writes to.
func (e ElementRead) Style() *computed.Computed { return e.on.c }

// Image is the element as the writer of an image's text asks it.
func (e ElementRead) Image() ImageElement { return e.on }

// Units is the element's own answer, asked here without the interface: through it
// each length measured would be an allocation.
func (e ElementRead) Units(d *values.Dim) *values.Units { return e.on.Units(d) }

// Place computes the longhand name of the element's style from specified.
func (e ElementRead) Place(name string, specified any) {
	longhands[properties.Index[name]].prop.place(e.on, specified)
}

// LonghandOf is the longhand d stands for where it gives name: the physical side
// of a logical one, as the element's text flows.
func (e ElementRead) LonghandOf(name string, d *rules.Declaration) string { return e.on.keyOf(name, d) }

// SettledLate is what late, d's late value, settles to for the longhand name.
func (e ElementRead) SettledLate(name string, d *rules.Declaration, late any) LateEntry {
	return e.on.settledFor(&longhands[properties.Index[name]], d, late)
}

// LineCount is flex-line-count on the element.
func (e ElementRead) LineCount(specified values.Whole) int { return e.on.resolveLineCount(specified) }

// SnappedWidth is the line width w as the element's display draws it.
func (e ElementRead) SnappedWidth(w float32) float32 { return e.on.env.snap(w, true) }

//nolint:gochecknoglobals // a blank style the values of no element compute on
var initialStyle0 = initialStyle()

// BlankElement answers for no element of a page: one of the initial style, for a
// value that has to be read without one.
func BlankElement() Answers {
	return &ctx{
		c:      initialStyle0,
		parent: initialStyle0,
		env:    &measures{},
		sized:  true,
		lined:  true,
	}
}

// HeldValue is the value s holds of the longhand name, false for a longhand that
// keeps none.
func HeldValue(name string, s *computed.Computed) (any, bool) {
	value := longhands[properties.Index[name]].prop.value
	if value == nil {
		return nil, false
	}

	return value(s), true
}
