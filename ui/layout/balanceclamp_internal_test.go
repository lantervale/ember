package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestTextWrapStyleTakesTheLinesALineClampShowsAsAParagraph(t *testing.T) {
	t.Parallel()
	const words = "aa bb cc dd ee ff gg hh"
	for _, c := range []struct {
		name    string
		style   computed.WrapStyle
		lines   int
		content string
		want    []string
	}{
		{"all the text fits", computed.WrapBalance, 3, words, []string{"aa bb cc dd", "ee ff gg hh"}},
		{"the text ends with the clamp", computed.WrapBalance, 2, words, []string{"aa bb cc dd", "ee ff gg hh"}},
		{"one line", computed.WrapBalance, 1, words, []string{"aa bb cc dd ee…"}},
		{
			"more text",
			computed.WrapBalance, 2, "aa bb cc dd ee ffffffff ggggggggggg",
			[]string{"aa bb cc dd", "ee ffffffff…"},
		},
		{
			"more text, too few words to score",
			computed.WrapBalance, 2, "aaaaaa bbbbbb cc dddddddddddddd",
			[]string{"aaaaaa", "bbbbbb cc…"},
		},
		{
			"a word alone on the last line shown, pretty",
			computed.WrapPretty, 2, "aa bb cc dd ee ff ggggggggggggg",
			[]string{"aa bb cc dd", "ee ff…"},
		},
	} {
		p := el(dom.P, func(st *computed.Computed) {
			wrapped(150, c.style)(st)
			st.LineClamp = c.lines
		}, text(c.content))

		tr := lay(el(dom.Div, block, p), 300)

		assert.Equal(t, c.want, spaceless(rows(tr.Of[p])), c.name)
	}
}

func TestBalanceEvensTheLinesTheClampOfABlockRoundThemShows(t *testing.T) {
	t.Parallel()
	above := el(dom.P, block, text("aa"))
	p := el(dom.P, wrapped(150, computed.WrapBalance), text("aa bb cc dd ee ff gg hh ii jj kk"))
	clamp := el(dom.Div, func(st *computed.Computed) {
		block(st)
		st.LineClamp = 3
	}, above, p)

	tr := lay(el(dom.Div, block, clamp), 300)

	assert.Equal(t, []string{"aa bb cc dd ee", "ff gg hh ii jj…"}, spaceless(rows(tr.Of[p])))
}

// The lines are broken for all the text first, to find how many the height holds.
func TestBalanceEvensTheLinesAHeightClampsTo(t *testing.T) {
	t.Parallel()
	p := el(dom.P, func(st *computed.Computed) {
		wrapped(150, computed.WrapBalance)(st)
		st.ClampAuto = true
		st.Size.Height = computed.Px(20)
	}, text("aa bb cc dd ee ff gg hh ii jj kk"))

	tr := lay(el(dom.Div, block, p), 300)

	assert.Equal(t, []string{"aa bb cc dd ee", "ff gg hh ii jj…"}, spaceless(rows(tr.Of[p])))
}
