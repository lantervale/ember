package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestAPlainValueIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	read := func(v []Component) bool { return isWord(v[0], "ellipsis") }
	l := plainly(read)

	value, ok := l.read([]Component{component(t, "text-overflow: Ellipsis")})
	assert.True(t, ok)
	assert.True(t, value, "whatever the case")

	value, ok = l.read(nil)
	assert.False(t, ok, "a value of nothing")
	assert.False(t, value)
}

func TestThePlainLonghandsReadOnceAtParse(t *testing.T) {
	t.Parallel()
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

func TestAPlainValueIsStoredAsItIsAndInherited(t *testing.T) {
	t.Parallel()

	for declaration, c := range map[string]struct {
		stored func(*computed.Computed) any
		want   any
	}{
		"cursor: grab": {
			stored: func(c *computed.Computed) any { return c.Cursor },
			want:   computed.Cursor("grab"),
		},
		"grid-auto-flow: dense": {
			stored: func(c *computed.Computed) any { return c.OwnGrid().Flow },
			want:   computed.FlowRowDense,
		},
		"font-family: serif": {
			stored: func(c *computed.Computed) any { return c.Font.Family },
			want:   []string{"serif"},
		},
		"text-overflow: ellipsis": {
			stored: func(c *computed.Computed) any { return c.Ellipsis },
			want:   true,
		},
	} {
		style := resolvedOn(t, cascade.Element{}, declaration)
		property, _, _ := strings.Cut(declaration, ":")

		assert.Equal(t, c.want, c.stored(style), declaration)
		assert.Equal(t, c.want, c.stored(inheriting(t, style, property)), "%s, inherited", declaration)
	}
}
