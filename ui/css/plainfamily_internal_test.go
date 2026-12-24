package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func TestAPlainLonghandIsReadThenStoredAsItIs(t *testing.T) {
	ellipsis := func(c *computed.Computed) *bool { return &c.Ellipsis }
	read := func(v []Component) bool { return isWord(v[0], "ellipsis") }
	d := describedPlain(ellipsis, flips[bool]())
	l := plainly(read)

	value, ok := l.read([]Component{component(t, "text-overflow: Ellipsis")})
	assert.True(t, ok)
	assert.True(t, value, "read whatever the case, with nothing of the element")

	value, ok = l.read(nil)
	assert.False(t, ok, "a value of nothing")
	assert.False(t, value, "is the zero value")

	x := &ctx{c: computed.Blank()}
	assert.True(t, d.resolve(x, true), "resolved as it is: the element changes nothing of it")

	p := met(describedPlain(ellipsis, flips[bool]()).engine(), plainly(read).prop())
	p.readAndPlace(x, []Component{component(t, "text-overflow: ellipsis")})
	assert.True(t, x.c.Ellipsis, "the table's entry is the described one")
	assert.False(t, p.anim.moves(), "a plain value flips halfway")
}

// The plain longhands read at parse, each in its own type, and placing what
// was read computes as reading on the element did.
func TestThePlainLonghandsReadOnceAtParse(t *testing.T) {
	cases := map[string]any{
		"cursor: Pointer":                  computed.Cursor("pointer"),
		"text-overflow: ellipsis":          true,
		"column-span: all":                 true,
		"-webkit-box-ordinal-group: 3":     3,
		"grid-auto-flow: dense column":     computed.FlowColumnDense,
		"user-select: NONE":                computed.SelectNone,
		"font-family: \"Go Mono\", serif":  []string{"Go Mono", "serif"},
		"container-name: none":             []string(nil),
		"text-decoration-line: underline":  computed.Underline,
		"border-image-repeat: round space": [2]computed.ImageRepeat{computed.RepeatRound, computed.RepeatSpace},
	}
	for text, want := range cases {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		assert.Equal(t, want, value, text)
	}
}

func TestPlacingAPlainValueComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := "cursor: grab; grid-auto-flow: dense; font-family: serif; text-overflow: ellipsis"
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

	assert.Equal(t, computed.Cursor("grab"), placed.Cursor)
	assert.Equal(t, computed.FlowRowDense, placed.OwnGrid().Flow)
	assert.Equal(t, []string{"serif"}, placed.Font.Family)
	assert.True(t, placed.Ellipsis)
	assert.Equal(t, read.Cursor, placed.Cursor)
	assert.Equal(t, read.OwnGrid().Flow, placed.OwnGrid().Flow)
	assert.Equal(t, read.Font.Family, placed.Font.Family)
	assert.Equal(t, read.Ellipsis, placed.Ellipsis)
}
