package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestANumberOfTheElementIsReadThenResolvedOnIt(t *testing.T) {
	grow := func(c *computed.Computed) *float32 { return &c.OwnFlex().Grow }
	d := describedOn(grow, (*ctx).resolveNumber, numbers(0, 1e9))

	value, ok := one(readNumber)([]Component{component(t, "flex-grow: calc(1 + 2)")})
	assert.True(t, ok)
	assert.Equal(t, typeNumber, value.Type(), "read as a number, with nothing of the element")

	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 16, rem: 16}
	assert.InDelta(t, 3, d.resolve(x, value), 1e-6, "its math worked out")

	_, ok = one(readNumber)([]Component{{Token: Token{Kind: Ident, Text: "auto"}}})
	assert.False(t, ok, "a word is no number")
}

// The numbers of the element read at parse, each in its own type.
func TestTheNumbersOfTheElementReadOnceAtParse(t *testing.T) {
	cases := map[string]func(t *testing.T, s any){
		"flex-shrink: 2": func(t *testing.T, s any) {
			t.Helper()
			assert.InDelta(t, 2, specifiedAs[Dim](t, s).Num, 1e-9)
		},
		"shape-image-threshold: 0.7": func(t *testing.T, s any) {
			t.Helper()
			assert.InDelta(t, 0.7, specifiedAs[Dim](t, s).Num, 1e-9)
		},
		"font-stretch: condensed": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.Stretch{Kind: values.StretchPercent, Percent: 75}, s)
		},
		"font-stretch: calc(50% * 2)": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.StretchMath, specifiedAs[values.Stretch](t, s).Kind)
		},
		"font-weight: bolder": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.Weight{Kind: values.WeightBolder}, s)
		},
		"font-weight: 650.4": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.Weight{Number: 650}, s, "rounded")
		},
		"font-weight: calc(300 + 1000)": func(t *testing.T, s any) {
			t.Helper()
			assert.Equal(t, values.WeightMath, specifiedAs[values.Weight](t, s).Kind)
		},
	}
	for text, check := range cases {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		check(t, value)
	}
}

// Placing what a number of the element read computes as reading it on the
// element did: math worked out, weights stepped from the parent's.
func TestPlacingANumberOfTheElementComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `flex-grow: calc(1 + 1); flex-shrink: 0.5; -webkit-box-flex: 3; shape-image-threshold: 1.5;
font-stretch: calc(50% * 3); font-weight: bolder`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = rules.NewDeclaration(rules.Parts{Name: decl.Name(), Source: decl.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.InDelta(t, 2, placed.OwnFlex().Grow, 1e-6)
	assert.InDelta(t, 0.5, placed.OwnFlex().Shrink, 1e-6)
	assert.InDelta(t, 3, placed.BoxFlex, 1e-6)
	assert.InDelta(t, 1, placed.OwnRare().ShapeImageThreshold, 1e-6, "clamped to 1")
	assert.InDelta(t, 150, placed.Font.Stretch, 1e-6)
	assert.InDelta(t, 700, placed.Font.Weight, 1e-6, "bolder than the parent's 400")

	assert.Equal(t, read.OwnFlex().Grow, placed.OwnFlex().Grow)
	assert.Equal(t, read.OwnFlex().Shrink, placed.OwnFlex().Shrink)
	assert.Equal(t, read.BoxFlex, placed.BoxFlex)
	assert.Equal(t, read.OwnRare().ShapeImageThreshold, placed.OwnRare().ShapeImageThreshold)
	assert.Equal(t, read.Font.Stretch, placed.Font.Stretch)
	assert.Equal(t, read.Font.Weight, placed.Font.Weight)
}
