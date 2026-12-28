//go:build chrome

package ui_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestRubyAlignSpreadsBasesAndAnnotationsAsInChrome holds where each character of a ruby's
// base and annotation starts to Chrome, under each ruby-align, in blocks that justify and
// ones that do not. Chrome counts the room before a sign to it, at the start of a text and
// after a letter, so neither is asked about; TestRubyAlignPlacesABaseInAColumnWiderThanIt
// holds the starts.
func TestRubyAlignSpreadsBasesAndAnnotationsAsInChrome(t *testing.T) {
	const sheet = `
		@font-face { font-family: Signs; src: url(signs.ttf); }
		body { margin: 0; font: 20px/60px Signs; text-spacing-trim: space-all; }
		p { margin: 0; width: 600px; }
		rt { font-size: 10px; }
	`
	const (
		closed      = "漢、字。"
		rightToLeft = "direction: rtl; ruby-align: space-between"
	)
	type pair struct{ base, annotation string }
	pairs := []pair{
		{"漢字", "a long annotation"},
		{"漢", "かなかなかな"},
		{"漢字仮名漢字仮名", "かなか"},
		{"漢字仮名漢字仮名", "か な"},
		{"漢字仮名漢字仮名", "ab"},
		{"ab", "かなかなかなかな"},
		{"ab cd", "かなかなかなかなかなかなかな"},
		{closed, "かなかなかなかなかなかなかな"},
		{"a漢b字", "かなかなかなかなかなかなかな"},
	}
	styles := []string{
		"", "ruby-align: space-around", "ruby-align: space-between", "ruby-align: center", "ruby-align: start",
		"text-align: justify", "text-align: justify; ruby-align: space-between",
		"text-align: justify; ruby-align: center", "text-justify: none", "letter-spacing: 2px",
		rightToLeft,
	}

	texts := make([]string, 0, 2*len(pairs))
	for _, p := range pairs {
		texts = append(texts, p.base, p.annotation)
	}
	font := signsFont(t, texts)
	fetch := ui.FetchFonts(func(_, _ string, _ ui.RequestModifiers) ([]byte, func() ([]byte, error)) { return font, nil })
	d := usual.Document(fetch, css.CSS(sheet))
	type sample struct{ style, text string }
	var samples []sample
	var written []*ui.Node
	for _, style := range styles {
		for _, p := range pairs {
			if style == rightToLeft && p.base == closed {
				continue // Chrome orders the closing punctuation with the annotation's text
			}
			annotation := html.Rt(ui.Text(p.annotation))
			ruby := html.Ruby(ui.Text(p.base), annotation)
			d.Body().Append(html.P(css.Style(style), ruby))
			samples = append(samples, sample{style, p.base}, sample{style, p.annotation})
			written = append(written, ruby.Children()[0], annotation.Children()[0])
		}
	}

	size := geom.V2(700, 300)
	d.Layout(size) // the page Chrome is given holds the fonts a layout asked for
	found, err := uichrome.Eval(d, size, `
		const range = document.createRange();
		const texts = [...document.querySelectorAll("ruby")].flatMap(r => [r.firstChild, r.lastChild.firstChild]);
		return texts.map(text => [...text.data].map((_, i) => {
			range.setStart(text, i);
			range.setEnd(text, i + 1);
			return range.getBoundingClientRect().x;
		}));`)
	require.NoError(t, err)
	var want [][]float64
	require.NoError(t, json.Unmarshal(found, &want))
	require.Len(t, want, len(samples))

	compared := 0
	for i, s := range samples {
		characters := []rune(s.text)
		for k, r := range characters {
			afterLetter := k > 0 && characters[k-1] > ' ' && characters[k-1] < 0x2000
			if k == 0 || r == ' ' || afterLetter && r >= 0x2000 {
				continue
			}
			rects := d.TextRects(written[i], k, k+1)
			require.NotEmpty(t, rects, "%q %d in %+v", r, k, s)
			compared++
			assert.InDelta(t, want[i][k], rects[0].X, uichrome.Tolerance, "%q %d in %+v", r, k, s)
		}
	}
	assert.Greater(t, compared, 900)
}
