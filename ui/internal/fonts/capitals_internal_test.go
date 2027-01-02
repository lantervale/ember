package fonts

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape/kerntest"
)

// TestACapitalIsKernedWithTheSpaceBesideIt has a font that kerns T with a space, in small capitals
// made of a smaller T: the large T and the space are drawn in one font, and the small one apart.
func TestACapitalIsKernedWithTheSpaceBesideIt(t *testing.T) {
	ttf, err := kerntest.Latin(map[string]int16{"T ": -300, " T": -300, "TT": -200})
	require.NoError(t, err)
	s := Builtin()
	require.NoError(t, s.Add("Kerned", 400, false, ttf))
	plain := computed.Font{Family: []string{"Kerned"}, Size: 20, Weight: 400}
	small := plain
	small.Caps = computed.SmallCaps
	smaller := plain
	smaller.Size = 14
	all := plain
	all.Caps = computed.AllSmallCaps

	for name, c := range map[string]struct {
		text, lead, trail string
		want              float32
	}{
		"a capital before a space": {"T", "", " n", s.AdvanceAmid(plain, "T", "", " ", "", "")},
		"a capital after a space":  {"T", "n ", "", s.AdvanceAmid(plain, "T", " ", "", "", "")},
		"a space between capitals": {" ", "T", "T", s.AdvanceAmid(plain, " ", "T", "T", "", "")},
		"a small one and a space":  {"t", "", " ", s.Advance(smaller, "T")},
		"two small ones":           {"t", "t", "", s.AdvanceAmid(smaller, "T", "T", "", "", "")},
		"a word of both":           {"Tt", " ", " ", s.AdvanceAmid(plain, "T", " ", "", "", "") + s.Advance(smaller, "T")},
		"in a long text": {
			"T", strings.Repeat("né ", 100), strings.Repeat(" né", 100),
			s.AdvanceAmid(plain, "T", " ", " ", "", ""),
		},
	} {
		assert.InDelta(t, c.want, s.AdvanceAmid(small, c.text, c.lead, c.trail, "", ""), 1e-3, name)
	}

	capital := s.AdvanceAmid(smaller, "T", " ", "", "", "")
	assert.InDelta(t, capital+s.Advance(smaller, "T"), s.AdvanceAmid(all, "Tt", " ", " ", "", ""), 1e-3,
		"all of them small: the capital with the space, the small letter with neither")
}
