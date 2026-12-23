package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

func TestAFilterListIsReadThenResolvedOnTheElement(t *testing.T) {
	v := items(componentsOf(`blur(1em) hue-rotate(0.5turn) grayscale(2) brightness() drop-shadow(1em 2px red) url(#soft)`))
	list, ok := readFilters(v)
	require.True(t, ok)
	require.Len(t, list, 6)
	assert.Equal(t, computed.Blur, list[0].kind)
	em10 := &ctx{c: computed.Blank(), em: 10, rem: 16}
	assert.InDelta(t, 10, em10.resolveLength(list[0].length).Px, 1e-6, "its em waiting for the element")
	assert.Equal(t, computed.HueRotate, list[1].kind)
	assert.Equal(t, computed.Grayscale, list[2].kind)
	assert.True(t, list[2].given)
	assert.False(t, list[3].given, "brightness() with nothing written")
	assert.Equal(t, computed.DropShadow, list[4].kind)
	assert.Equal(t, colourPlain, list[4].shadow.colour.Kind())
	assert.Equal(t, computed.FilterURL, list[5].kind)
	assert.Equal(t, "soft", list[5].ref)

	list, ok = readFilters(items(componentsOf("none")))
	assert.True(t, ok)
	assert.Nil(t, list)

	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}
	out := x.resolveFilters(readFiltersOf(t, `blur(1em) hue-rotate(0.5turn) grayscale(2) brightness() url(#soft)`))
	require.Len(t, out, 5)
	assert.Equal(t, computed.Filter{Kind: computed.Blur, Amount: 10}, out[0], "1em of 10px")
	assert.Equal(t, computed.Filter{Kind: computed.HueRotate, Amount: 180}, out[1], "half a turn in degrees")
	assert.Equal(t, computed.Filter{Kind: computed.Grayscale, Amount: 1}, out[2], "clamped to 1")
	assert.Equal(t, computed.Filter{Kind: computed.Brightness, Amount: 1}, out[3], "1 when nothing is written")
	assert.Equal(t, computed.Filter{Kind: computed.FilterURL, Ref: "soft"}, out[4])
	assert.Zero(t, out[4].Amount, "a url() filter has no amount")
}

func readFiltersOf(t *testing.T, text string) []specifiedFilter {
	t.Helper()

	list, ok := readFilters(items(componentsOf(text)))
	require.True(t, ok)

	return list
}

func TestTheFilterListsReadOnceAtParse(t *testing.T) {
	texts := []string{"filter: blur(2px) drop-shadow(1px 1px currentcolor)", "backdrop-filter: saturate(calc(1 + 1))"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		list := specifiedAs[[]specifiedFilter](t, value)
		assert.NotEmpty(t, list, text)
	}
}

// Placing what a filter list read computes as reading it on the element
// did: lengths and math in the element's units, the drop shadow's colour
// the element's.
func TestPlacingAFilterListComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `color: #abc; font-size: 20px;
filter: blur(0.5em) drop-shadow(1em 2px 3px) contrast(calc(1 + 0.5)) url(#soft);
backdrop-filter: sepia(3) hue-rotate(90deg) invert()`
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

	require.Len(t, placed.Filters, 4)
	assert.Equal(t, computed.Filter{Kind: computed.Blur, Amount: 10}, placed.Filters[0])
	shadow := computed.Shadow{X: 20, Y: 2, Blur: 3, Color: hex("#abc"), CurrentColor: true}
	assert.Equal(t, computed.Filter{Kind: computed.DropShadow, Shadow: shadow}, placed.Filters[1])
	assert.Equal(t, computed.Filter{Kind: computed.Contrast, Amount: 1.5}, placed.Filters[2])
	assert.Equal(t, computed.Filter{Kind: computed.FilterURL, Ref: "soft"}, placed.Filters[3])
	require.Len(t, placed.BackdropFilters, 3)
	assert.Equal(t, computed.Filter{Kind: computed.Sepia, Amount: 1}, placed.BackdropFilters[0], "clamped to 1")
	assert.Equal(t, computed.Filter{Kind: computed.HueRotate, Amount: 90}, placed.BackdropFilters[1])
	assert.Equal(t, computed.Filter{Kind: computed.Invert, Amount: 1}, placed.BackdropFilters[2])

	assert.Equal(t, read.Filters, placed.Filters)
	assert.Equal(t, read.BackdropFilters, placed.BackdropFilters)
}

// A drop-shadow() whose colour is currentcolor inside light-dark() keeps the
// mark, as the shadow lists do: the mark comes from the colour's resolve.
func TestADropShadowKeepsTheCurrentColorMarkInsideLightDark(t *testing.T) {
	t.Parallel()

	c := computedOf(t, "color: #abc; filter: drop-shadow(1px 1px light-dark(currentcolor, red))")
	require.Len(t, c.Filters, 1)
	assert.True(t, c.Filters[0].Shadow.CurrentColor)
	assert.Equal(t, hex("#abc"), c.Filters[0].Shadow.Color)
}
