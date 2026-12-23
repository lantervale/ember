package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestEveryLengthLonghandIsReadThenResolvedAndStored(t *testing.T) {
	margin := func(c *computed.Computed) *computed.Length { return &c.Margin.Top }
	d := describedLength(margin, anyLength)

	_, ok := d.read(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	s, ok := d.read([]Component{component(t, "margin-top: 2em")})
	assert.True(t, ok)
	assert.Equal(t, 2.0, s.dim.Em, "read with nothing of the element")

	x := &ctx{c: computed.Blank(), em: 10}
	p := lengthField(margin, anyLength)
	p.set(x, []Component{component(t, "margin-top: 2em")})
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Px: 20}, x.c.Margin.Top,
		"the table's entry is the described one")
	assert.True(t, p.anim.moves())
}
