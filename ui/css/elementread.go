//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// elementRead is an element whose declarations are read back once its style is
// worked out: what the inspector writes a value from and what a try tactic turns
// one on. It answers a reader as the element does, and says what its style, its
// longhands and its document give.
type elementRead struct {
	answers
	on *ctx
}

func readOf(x *ctx) elementRead { return elementRead{answers: x, on: x} }

// style is the element's, which place writes to.
func (e elementRead) style() *computed.Computed { return e.on.c }

// units is the element's own answer, asked here without the interface: through it
// each length measured would be an allocation.
func (e elementRead) units(d *values.Dim) *values.Units { return e.on.units(d) }

// place computes the longhand name of the element's style from specified.
func (e elementRead) place(name string, specified any) {
	longhands[properties.Index[name]].prop.place(e.on, specified)
}

// longhandOf is the longhand d stands for where it gives name: the physical side
// of a logical one, as the element's text flows.
func (e elementRead) longhandOf(name string, d *rules.Declaration) string { return e.on.keyOf(name, d) }

// settledLate is what late, d's late value, settles to for the longhand name.
func (e elementRead) settledLate(name string, d *rules.Declaration, late any) lateEntry {
	return e.on.settledFor(&longhands[properties.Index[name]], d, late)
}

// lineCount is flex-line-count on the element.
func (e elementRead) lineCount(specified values.Whole) int { return e.on.resolveLineCount(specified) }

// snappedWidth is the line width w as the element's display draws it.
func (e elementRead) snappedWidth(w float32) float32 { return e.on.env.snap(w, true) }

//nolint:gochecknoglobals // a blank style the values of no element compute on
var initialStyle0 = initialStyle()

// blankElement answers for no element of a page: one of the initial style, for a
// value that has to be read without one.
func blankElement() answers {
	return &ctx{
		c:      initialStyle0,
		parent: initialStyle0,
		env:    &measures{},
		sized:  true,
		lined:  true,
	}
}

// heldValue is the value s holds of the longhand name, false for a longhand that
// keeps none.
func heldValue(name string, s *computed.Computed) (any, bool) {
	value := longhands[properties.Index[name]].prop.value
	if value == nil {
		return nil, false
	}

	return value(s), true
}
