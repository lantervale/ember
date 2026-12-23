package paint //nolint:testpackage // white-box: builds box trees by hand and cuts text as the painter does

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lineShown is what a 400-point view shows of a line of text moved left
// by scroll, its style edited by edit.
func lineShown(s string, scroll float32, rtl bool, edit func(*computed.Computed)) *recorder {
	st := computed.Initial()
	st.Font.Size = 20
	if edit != nil {
		edit(st)
	}
	width := twod.Measure(s, twod.FontSize(20)).X + st.Spacing(s)
	run := text(-scroll, 0, s, st)
	run.Size.X = width
	run.Lines[0].Rect.W = width
	run.Lines[0].RTL = rtl
	r := newRecorder()
	Paint(r, &box.Tree{Root: el(0, 0, 400, 300, nil, run)})

	return r
}

func TestALongLineDrawsOnlyWhatShows(t *testing.T) {
	const unit = "AVA office To. "
	line := strings.Repeat(unit, 2000)
	for name, edit := range map[string]func(*computed.Computed){
		"plain":    nil,
		"spaced":   func(s *computed.Computed) { s.WordSpacing = computed.Spacing{Px: 3} },
		"letters":  func(s *computed.Computed) { s.LetterSpacing = computed.Spacing{Px: 2} },
		"shadowed": func(s *computed.Computed) { s.TextShadows = []computed.Shadow{{X: 1, Y: 1}} },
		"rtl":      nil,
	} {
		t.Run(name, func(t *testing.T) {
			r := lineShown(line, 50000, name == "rtl", edit)
			drawn := 0
			for _, o := range r.of("text") {
				drawn += len(o.Text)
			}
			require.NotZero(t, drawn, "the middle of the line shows")
			assert.Less(t, drawn, 3*longText, "of %d characters", len(line))
		})
	}
}

// The chunks stand where the line drawn whole has them, kerned with the
// text beside them.
func TestTheChunksOfALongLineStandWhereItsTextDoes(t *testing.T) {
	const scroll = 50000
	line := strings.Repeat("AVATo", 2000)
	texts := lineShown(line, scroll, false, nil).of("text")
	require.NotEmpty(t, texts)

	at := 0
	for at < len(line) && twod.Measure(line[:at], twod.FontSize(20)).X-scroll < texts[0].At.X-1 {
		at = chunkEnd(line, at)
	}
	require.NotZero(t, at, "the first chunks are out of view")
	for _, o := range texts {
		assert.Equal(t, line[at:at+len(o.Text)], o.Text)
		before := twod.Measure(line[:at], twod.FontSize(20), twod.Amid("", line[at:at+5])).X
		assert.InDelta(t, before-scroll, o.At.X, 0.1, "the chunk from character %d", at)
		at += len(o.Text)
	}
}

func TestAShortLineIsDrawnWhole(t *testing.T) {
	line := strings.Repeat("a", longText)
	texts := lineShown(line, 0, false, nil).of("text")
	require.Len(t, texts, 1)
	assert.Equal(t, line, texts[0].Text)
}

func TestChunksEndBetweenGraphemes(t *testing.T) {
	for name, unit := range map[string]string{
		"letters": "abc",
		"family":  "👩‍👩‍👧",
		"accents": "é̂",
		"flags":   "🇫🇷",
	} {
		t.Run(name, func(t *testing.T) {
			line := strings.Repeat(unit, 6000/len(unit))
			for at := 0; at < len(line); {
				end := chunkEnd(line, at)
				require.Greater(t, end, at)
				if name != "letters" {
					assert.Zero(t, end%len(unit), "cut inside a cluster")
				}
				at = end
			}
		})
	}
}

func TestALongDottedUnderlineDrawsOnlyTheDotsThatShow(t *testing.T) {
	underline := func(s *computed.Computed) {
		s.TextDecoration = computed.TextDecoration{Line: computed.Underline, Style: computed.DecorationDotted, Color: red}
		s.Decorations = []computed.Decoration{{TextDecoration: s.TextDecoration, Font: s.Font}}
	}
	r := lineShown(strings.Repeat("abcdefghi ", 5000), 100000, false, underline)

	dots := r.of("rect", "circle")
	require.NotEmpty(t, dots)
	assert.Less(t, len(dots), 1000)
	for _, d := range dots {
		assert.True(t, overlaps(d.Rect, geom.Rect{X: -20, Y: -20, W: 440, H: 400}) || d.Kind == "circle", "%v", d)
	}
}
