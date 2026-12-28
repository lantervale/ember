package css //nolint:testpackage // tests the unexported alignment grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAlignmentValuesCarryTheirBaselineAndOverflowPosition(t *testing.T) {
	cases := []struct {
		src  string
		want computed.Align
	}{
		{"last baseline", computed.AlignLastBaseline},
		{"first baseline", computed.AlignBaseline},
		{"safe center", computed.AlignCenter | computed.AlignSafe},
		{"unsafe flex-end", computed.AlignFlexEnd | computed.AlignUnsafe},
		{"safe anchor-center", computed.AlignAnchorCenter | computed.AlignSafe},
		{"flow-start", computed.AlignFlexStart},
		{"safe flow-end", computed.AlignFlexEnd | computed.AlignSafe},
	}
	for _, c := range cases {
		v := items(componentsOf(c.src))
		assert.NoError(t, justifySelf.check(v), c.src)
		assert.Equal(t, c.want, alignOf(v), c.src)
	}
	for _, src := range []string{"safe baseline", "baseline last", "center safe", "safe normal", "first"} {
		assert.Error(t, alignSelf.check(items(componentsOf(src))), src)
	}
	assert.Error(t, alignContent.check(items(componentsOf("last baseline"))))
	assert.Error(t, justifyContent.check(items(componentsOf("baseline"))))
}
