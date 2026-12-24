package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// displayOf is the seven fields of c display sets, as one.
func displayOf(c *computed.Computed) values.Display {
	return values.NewDisplay(values.DisplayParts{
		Type:      c.Display,
		ListItem:  c.ListItem,
		FlowRoot:  c.FlowRoot,
		Table:     c.Table,
		TablePart: c.TablePart,
		Ruby:      c.Ruby,
		WebkitBox: c.WebkitBox,
	})
}

func TestDisplayIsReadThenResolvedAndStored(t *testing.T) {
	t.Parallel()
	d := describedDisplay()

	_, ok := one(readDisplay)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readDisplay(word("ruby-base"))
	assert.False(t, ok, "a word that is no display reads as nothing")

	cell, ok := readDisplay(component(t, "display: table-cell"))
	assert.True(t, ok)
	assert.Equal(t, values.NewDisplay(values.DisplayParts{Type: computed.Block, TablePart: computed.TableCell}), cell,
		"a table part is a block with its part beside, read with nothing of the element")
	inlineTable, _ := readDisplay(component(t, "display: inline-table"))
	assert.Equal(t, values.NewDisplay(values.DisplayParts{Type: computed.InlineBlock, Table: true}), inlineTable)
	box, _ := readDisplay(component(t, "display: -webkit-inline-box"))
	assert.Equal(t, values.NewDisplay(values.DisplayParts{Type: computed.InlineFlex, WebkitBox: true}), box)

	x := &ctx{c: computed.Blank()}
	assert.Equal(t, cell, d.resolve(x, cell), "display is its own computed value")

	p := bothHalves["display"]
	p.readAndPlace(x, []Component{component(t, "display: list-item")})
	assert.Equal(t, values.NewDisplay(values.DisplayParts{Type: computed.Block, ListItem: true}), displayOf(x.c),
		"the table's entry is the described one")
	assert.NotNil(t, p.read, "a declaration reads it once, at parse")

	child := computed.Blank()
	p.inherit(child, x.c)
	assert.Equal(t, displayOf(x.c), displayOf(child), "inherited whole")
}

// What the table's entry reads at parse and places on the element is what
// its set gives, for every word of display.
func TestADisplayPlacedIsTheDisplaySet(t *testing.T) {
	t.Parallel()
	p := bothHalves["display"]
	for name := range displays {
		v := []Component{word(name)}
		set := &ctx{c: computed.Blank()}
		p.readAndPlace(set, v)

		s, ok := p.read(v)
		require.True(t, ok, name)
		placed := &ctx{c: computed.Blank()}
		p.place(placed, s)

		assert.Equal(t, displayOf(set.c), displayOf(placed.c), name)
	}
}

// A display that moves keeps the element's box to the end: from none the
// box shows all along, to none it shows until the end.
func TestADisplayMovingKeepsTheBox(t *testing.T) {
	t.Parallel()
	none, block := computed.Blank(), computed.Blank()
	none.Display = computed.DisplayNone
	block.Display, block.FlowRoot = computed.Block, true
	p := bothHalves["display"]
	assert.Equal(t, discrete, p.anim.kind)

	dst := computed.Blank()
	p.anim.lerp(dst, none, block, 0.1)
	assert.Equal(t, displayOf(block), displayOf(dst), "from none, the box is there from the start")
	p.anim.lerp(dst, block, none, 0.9)
	assert.Equal(t, displayOf(block), displayOf(dst), "to none, the box stays to the end")
	p.anim.lerp(dst, block, none, 1)
	assert.Equal(t, displayOf(none), displayOf(dst))
}
