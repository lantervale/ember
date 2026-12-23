package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// attributes is an element that is only its attributes.
type attributes map[string]string

func (attributes) Custom(string) (any, bool)      { return nil, false }
func (attributes) Environment(string) (any, bool) { return nil, false }

func (attributes) SiblingPlace() (int, int) { return 1, 1 }

func (a attributes) Attribute(name string) (string, bool) {
	text, set := a[name]

	return text, set
}

func TestALateWidthAsksTheElementItsAttributes(t *testing.T) {
	t.Parallel()

	px, ok := lateWidth(t, "width: attr(data-w px)").For(attributes{"data-w": "10"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "10px"), px.Specified)

	em, ok := lateWidth(t, "width: attr(data-w em)").For(attributes{"data-w": "2"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "2em"), em.Specified)

	percent, ok := lateWidth(t, "width: attr(data-w %)").For(attributes{"data-w": "50"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "50%"), percent.Specified)

	fallback, ok := lateWidth(t, "width: attr(data-w px, 7px)").For(attributes{})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "7px"), fallback.Specified)

	calc, ok := lateWidth(t, "width: calc(attr(data-w px) * 2)").For(attributes{"data-w": "10"})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(10px * 2)"), calc.Specified)

	invalid := map[string]attributes{
		"width: attr(data-w px)":     {},
		"width: attr(data-w px) ":    {"data-w": "ten"},
		"width: attr(data-w number)": {"data-w": "10"},
		"width: attr(data-w nope)":   {"data-w": "10"},
		"width: attr(data-w)":        {"data-w": "10px"},
	}
	for text, el := range invalid {
		_, settled := lateWidth(t, text).For(el)
		assert.False(t, settled, text)
	}
}

func TestWhatAnAttributeGivesIsTainted(t *testing.T) {
	t.Parallel()
	d := declaration(t, "width: attr(data-w px)")

	replaced, ok := replaceVariables(attributes{"data-w": "10"}, sourceOf(&d).value)
	require.True(t, ok)
	assert.True(t, anyTainted(replaced), "an address built from it would be refused")
}

func TestOnlyAnUntypedAttributeIsLateAtParse(t *testing.T) {
	t.Parallel()

	late := map[string]bool{
		"width: attr(data-w px)":                       true,
		"width: attr(data-w)":                          true,
		"width: attr(data-w %, var(--w))":              true,
		"width: attr(data-w type(<length>))":           false,
		"width: calc(attr(data-w type(<length>)) * 2)": false,
		"width: attr(data-w raw-string)":               true,
	}
	for text, isLate := range late {
		d := declaration(t, text)
		if isLate {
			assert.NotNil(t, d.Late(), text)
		} else {
			assert.Nil(t, d.Late(), text)
		}
	}
}

// attributedWidths are the widths of divs under sheet, each with the
// attribute data-w set as attrs says, by id.
func attributedWidths(t *testing.T, sheet string, attrs map[string]string) map[string]computed.Length {
	t.Helper()
	sh, warns := Parse("attr.css", sheet, Browser())
	require.Empty(t, warns)
	divs := map[string]*dom.Node{}
	var kids []*dom.Node
	for id, value := range attrs {
		d := el(dom.Div, id)
		if value != "" {
			d.SetAttr("data-w", value)
		}
		divs[id] = d
		kids = append(kids, d)
	}
	Compute(page(kids...), []*Sheet{sh})

	widths := map[string]computed.Length{}
	for id, d := range divs {
		widths[id] = styleOf(d).Size.Width
	}

	return widths
}

func TestAnAttributeWidthComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	widths := attributedWidths(t, `
		#a { width: attr(data-w px) }
		#b { width: attr(data-w px, 7px) }
		#c { width: attr(data-w px) }
		#d { width: attr(data-w %) }
		#e { width: calc(attr(data-w px) * 2) }
		#f { width: attr(data-w) }
	`, map[string]string{"a": "10", "b": "", "c": "ten", "d": "50", "e": "10", "f": "10px"})

	assert.Equal(t, float32(10), widths["a"].Px)
	assert.Equal(t, float32(7), widths["b"].Px, "no attribute: the fallback")
	assert.Equal(t, computed.Auto, widths["c"].Kind, "no number: unset")
	assert.Equal(t, float32(50), widths["d"].Percent)
	assert.Equal(t, float32(20), widths["e"].Px)
	assert.Equal(t, computed.Auto, widths["f"].Kind, "a string is no width")
}

func TestAnAttributeWidthIsTheElementsOwn(t *testing.T) {
	sh, warns := Parse("attr.css", ".w { width: attr(data-w px) }", Browser())
	require.Empty(t, warns)
	settled := countingWidth(t, sh)
	a, b := el(dom.Div, "a", "w"), el(dom.Div, "b", "w")
	a.SetAttr("data-w", "10")
	b.SetAttr("data-w", "20")
	root := page(a, b)
	tr := NewTransitions()

	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(10), styleOf(a).Size.Width.Px)
	assert.Equal(t, float32(20), styleOf(b).Size.Width.Px, "alike but for the attribute: no style shared")
	assert.Equal(t, 2, *settled, "settled on each element")
	for _, e := range tr.vars.subs.entries {
		assert.False(t, e.isSettled, "an attribute's answer is kept for no other element")
	}

	b.SetAttr("data-w", "30")
	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(30), styleOf(b).Size.Width.Px, "the attribute changed, so the width did")
}
