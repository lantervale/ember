//go:build chrome

package ui_test

import (
	"image"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/colourfont/colourtest"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestTheFontOfAnEmojiIsTakenFromTheListAsInChrome measures signs with a selector or a tone in a page's font of
// pictures, in one of outlines and in the machine's: each has widths of its own.
func TestTheFontOfAnEmojiIsTakenFromTheListAsInChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font of emoji is the Mac's")
	}
	picture := colourtest.Bitmap{PNG: colourtest.PNG(image.NewNRGBA(image.Rect(0, 0, 64, 64)))}
	pictures := colourtest.Build(colourtest.Options{
		Family:  "Pictured",
		Strikes: map[int]map[rune]colourtest.Bitmap{64: {'☺': picture, '♥': picture, '1': picture}},
	})
	files := map[string][]byte{"pictures.ttf": pictures, "outlines.ttf": goregular.TTF}
	fetch := usual.NoneHeld(func(url, _ string) ([]byte, error) { return files[url], nil })

	d := usual.Document(ui.SystemFonts(), ui.FetchFonts(fetch), css.CSS(`
		@font-face {
			font-family: Pictures;
			src: url(pictures.ttf);
		}

		@font-face {
			font-family: Outlines;
			src: url(outlines.ttf);
		}

		@font-face {
			font-family: Ranged;
			src: url(pictures.ttf);
			unicode-range: U+263A, U+31, U+2665, U+FE0F, U+20E3;
		}

		body {
			margin: 0;
			font-size: 40px;
			line-height: 60px;
		}

		span {
			display: inline-block;
		}
	`))
	for _, list := range []string{
		"Helvetica", "Pictures", "Outlines", "Helvetica, Pictures", "Outlines, Pictures", "Ranged, Helvetica",
		"Helvetica, Ranged",
	} {
		line := html.Div(css.Style("font-family: " + list))
		for _, text := range []string{
			"☺", "☺\ufe0f", "♥\ufe0f", "1\ufe0f\u20e3", "1\ufe0f", "1", "✌🏻", "😀", "a☺\ufe0fb",
		} {
			line.Append(html.Span(ui.Text(text)))
		}
		d.Body().Append(line)
	}
	fonts.Of(d).Await()
	size := geom.V2(900, 700)
	landed(t, d, size)

	r := uichrome.Match(t, d, size)

	assert.Empty(t, d.Warnings())
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestSignsAreEmojiByFontVariantEmojiAsInChrome measures signs that Helvetica has, each as wide as an emoji
// where the property makes one of it, and as its letter where not. Each value has a page of its own: Chrome 158 keeps
// the words it has shaped without regard to the property, and shows a later line of the page as the first.
func TestSignsAreEmojiByFontVariantEmojiAsInChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font of emoji is the Mac's")
	}
	for _, value := range []string{"normal", "text", "emoji", "unicode"} {
		t.Run(value, func(t *testing.T) {
			d := usual.Document(ui.SystemFonts(), css.CSS(`
				body {
					margin: 0;
					font: 40px/60px Helvetica;
				}

				span {
					display: inline-block;
				}
			`))
			line := html.Div(css.Style("font-variant-emoji: " + value))
			for _, text := range []string{
				"☺", "☺\ufe0e", "☺\ufe0f", "☺☺", "a☺a", "☺\u0301", "©",
				"1", "12", "1\ufe0f\u20e3", "#", "😀", "a", "word",
			} {
				line.Append(html.Span(ui.Text(text)))
			}
			d.Body().Append(line)
			fonts.Of(d).Await()
			size := geom.V2(1100, 400)

			uichrome.Match(t, d, size)
		})
	}
}
