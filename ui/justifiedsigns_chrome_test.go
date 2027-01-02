//go:build chrome

package ui_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// signsFont is Go Regular with every character of texts it lacks drawn by its m.
func signsFont(t *testing.T, texts []string) []byte {
	t.Helper()
	f, err := sfnt.Parse(goregular.TTF)
	require.NoError(t, err)

	var buf sfnt.Buffer
	glyphs := map[rune]uint16{}
	glyph := func(r rune) uint16 {
		g, glyphErr := f.GlyphIndex(&buf, r)
		require.NoError(t, glyphErr)

		return uint16(g)
	}
	for r := rune(0x20); r < 0x2100; r++ {
		if g := glyph(r); g != 0 {
			glyphs[r] = g
		}
	}
	for _, text := range texts {
		for _, r := range text {
			if glyphs[r] == 0 {
				glyphs[r] = glyph('m')
			}
		}
	}

	return withCmap(t, goregular.TTF, cmap4(glyphs))
}

// TestJustifiedTextTakesRoomBesideSignsAsInChrome holds where each character of justified
// texts starts to Chrome: their room goes to the spaces, and round ideographs, kana,
// punctuation and boxes. Chrome counts the room between a letter and a sign to the sign,
// ember to the letter, so a sign after a letter is not asked about.
func TestJustifiedTextTakesRoomBesideSignsAsInChrome(t *testing.T) {
	const sheet = `
		@font-face { font-family: Signs; src: url(signs.ttf); }
		body { margin: 0; font: 20px/30px Signs; text-spacing-trim: space-all; }
		p { margin: 0; width: 209px; text-align: justify; }
		i { display: inline-block; width: 10px; height: 10px; }
	`
	const mixed = "漢字 is the capital 都市 of a country である大都市"
	texts := []string{
		mixed,
		"漢字仮名交文章例文漢字仮名交文章例文",
		"漢字、「かな」、カタカナと、句読点。を含む文章の例です",
		"only Latin words stand on these lines and nothing else",
		"한국어漢字가운데한국어漢字가운데",
		"漢字12仮名34漢字56仮名78漢字90",
		"ab\u3000cd\u3000efgh漢字\u3000仮名\u3000kl\u3000mnop\u3000qr漢字",
		"東\u2066京都東京\u2069都東京都か\u3099字か\u3099字漢\u0301字東京都東京",
		"漢字\u00a0仮名\u00a0漢字仮名漢字仮名漢字",
	}
	styles := []string{
		"", "text-align-last: justify", "text-justify: inter-word", "text-justify: none", "letter-spacing: 2px",
		"text-align: center", "direction: rtl", "white-space: pre-wrap", "white-space: break-spaces",
		"white-space: pre-wrap; text-align-last: justify", "white-space: break-spaces; text-align-last: justify",
	}

	font := signsFont(t, texts)
	fetch := ui.FetchFonts(func(_, _ string, _ ui.RequestModifiers) ([]byte, func() ([]byte, error)) { return font, nil })
	d := usual.Document(fetch, css.CSS(sheet))
	type sample struct{ style, text string }
	var samples []sample
	var written []*ui.Node
	for _, style := range styles {
		for _, text := range texts {
			if style == "direction: rtl" && text == mixed {
				continue // Chrome counts the places of such a line from its end, ember from its start
			}
			samples = append(samples, sample{style, text})
			p := html.P(css.Style(style), ui.Text(text))
			written = append(written, p)
			d.Body().Append(p)
		}
	}

	size := geom.V2(400, 300)
	d.Layout(size) // the page Chrome is given holds the fonts a layout asked for
	found, err := uichrome.Eval(d, size, `
		const range = document.createRange();
		return [...document.querySelectorAll("p")].map(p => [...p.firstChild.data].map((_, i) => {
			range.setStart(p.firstChild, i);
			range.setEnd(p.firstChild, i + 1);
			const box = range.getBoundingClientRect();
			return [box.x, box.y - p.getBoundingClientRect().y, box.width];
		}));`)
	require.NoError(t, err)
	var want [][][3]float64
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(samples))

	compared := 0
	for i, s := range samples {
		characters := []rune(s.text)
		top := d.BorderBox(written[i]).Y
		for k := range characters {
			followsLetter := k > 0 && characters[k-1] < 0x2000 && characters[k-1] != ' ' && characters[k-1] != '\u00a0' ||
				k > 0 && characters[k-1] >= 0xac00 && characters[k-1] < 0xd7a4
			rects := d.TextRects(written[i].Children()[0], k, k+1)
			if len(rects) == 0 || want[i][k][2] == 0 || followsLetter && characters[k] >= 0x2000 {
				continue
			}

			compared++
			line := math.Round((want[i][k][1] - 3) / 30)
			assert.InDelta(t, line, math.Round(float64(rects[0].Y-top-3)/30), 0.1, "line of %q %d in %+v", characters[k], k, s)
			assert.InDelta(t, want[i][k][0], rects[0].X, uichrome.Tolerance, "%q %d in %+v", characters[k], k, s)
		}
	}
	assert.Greater(t, compared, 1000)
}
