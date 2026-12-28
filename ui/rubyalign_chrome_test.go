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

const closedBase = "漢、字。"

// rubySample is a ruby of a base and its annotation, each in a style of its own: the
// ruby's block's, and the rt's.
type rubySample struct {
	base, annotation    string
	block, ofAnnotation string
}

func rubyPairs() []rubySample {
	return []rubySample{
		{base: "漢字", annotation: "a long annotation"},
		{base: "漢", annotation: "かなかなかな"},
		{base: "漢字仮名漢字仮名", annotation: "かなか"},
		{base: "漢字仮名漢字仮名", annotation: "か な"},
		{base: "漢字仮名漢字仮名", annotation: "ab"},
		{base: "ab", annotation: "かなかなかなかな"},
		{base: "ab cd", annotation: "かなかなかなかなかなかなかな"},
		{base: closedBase, annotation: "かなかなかなかなかなかなかな"},
		{base: "a漢b字", annotation: "かなかなかなかなかなかなかな"},
	}
}

func TestRubyAlignSpreadsBasesAndAnnotationsAsInChrome(t *testing.T) {
	const rightToLeft = "direction: rtl; ruby-align: space-between"
	styles := []string{
		"", "ruby-align: space-around", "ruby-align: space-between", "ruby-align: center", "ruby-align: start",
		"text-align: justify", "text-align: justify; ruby-align: space-between",
		"text-align: justify; ruby-align: center", "text-justify: none", "letter-spacing: 2px",
		rightToLeft,
	}

	var samples []rubySample
	for _, style := range styles {
		for _, ruby := range rubyPairs() {
			if style == rightToLeft && ruby.base == closedBase {
				continue // Chrome orders the closing punctuation with the annotation's text
			}
			ruby.block = style
			samples = append(samples, ruby)
		}
	}
	matchRubyTexts(t, samples)
}

// An annotation keeps a text-align of its own under space-around, and no other ruby-align.
func TestTheTextAlignOfAnAnnotationHoldsAsInChrome(t *testing.T) {
	styles := []string{
		"text-align: start", "text-align: left", "text-align: center", "text-align: right", "text-align: end",
		"text-align: justify", "text-align-last: center", "text-align: center; text-align-last: justify",
		"text-align: center; text-align-last: right", "text-align: center; ruby-align: space-between",
		"text-align: right; ruby-align: center", "text-align: right; ruby-align: start",
	}

	var samples []rubySample
	for _, style := range styles {
		for _, ruby := range rubyPairs() {
			ruby.ofAnnotation = style
			samples = append(samples, ruby)
		}
	}
	matchRubyTexts(t, samples)
}

// matchRubyTexts holds where each character of the bases and annotations of samples starts
// to Chrome. Chrome counts the room before a sign to it, at the start of a text and after a
// letter, so neither is asked about; TestRubyAlignPlacesABaseInAColumnWiderThanIt holds the
// starts.
func matchRubyTexts(t *testing.T, samples []rubySample) {
	t.Helper()
	const sheet = `
		@font-face { font-family: Signs; src: url(signs.ttf); }
		body { margin: 0; font: 20px/60px Signs; text-spacing-trim: space-all; }
		p { margin: 0; width: 600px; }
		rt { font-size: 10px; }
	`
	var texts []string
	for _, s := range samples {
		texts = append(texts, s.base, s.annotation)
	}
	font := signsFont(t, texts)
	fetch := ui.FetchFonts(func(_, _ string, _ ui.RequestModifiers) ([]byte, func() ([]byte, error)) { return font, nil })
	d := usual.Document(fetch, css.CSS(sheet))
	var written []*ui.Node
	for _, s := range samples {
		annotation := html.Rt(css.Style(s.ofAnnotation), ui.Text(s.annotation))
		ruby := html.Ruby(ui.Text(s.base), annotation)
		d.Body().Append(html.P(css.Style(s.block), ruby))
		written = append(written, ruby.Children()[0], annotation.Children()[0])
	}

	want := chromeRubyStarts(t, d)
	require.Len(t, want, len(texts))

	compared := 0
	for i, text := range texts {
		characters := []rune(text)
		for k, r := range characters {
			afterLetter := k > 0 && characters[k-1] > ' ' && characters[k-1] < 0x2000
			if k == 0 || r == ' ' || afterLetter && r >= 0x2000 {
				continue
			}
			rects := d.TextRects(written[i], k, k+1)
			require.NotEmpty(t, rects, "%q %d in %+v", r, k, samples[i/2])
			compared++
			assert.InDelta(t, want[i][k], rects[0].X, uichrome.Tolerance, "%q %d in %+v", r, k, samples[i/2])
		}
	}
	assert.Greater(t, compared, 8*len(samples))
}

// chromeRubyStarts is where Chrome starts each character of each ruby of d, laid out, its
// base's then its annotation's.
func chromeRubyStarts(t *testing.T, d *ui.Document) [][]float64 {
	t.Helper()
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

	var starts [][]float64
	require.NoError(t, json.Unmarshal(found, &starts))

	return starts
}
