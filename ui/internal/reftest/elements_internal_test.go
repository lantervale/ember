package reftest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func laidOut(t *testing.T, page string) *ui.Document {
	t.Helper()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "page.html"), []byte(page), 0o600))
	p, err := ReadPage(root, "page.html")
	require.NoError(t, err)

	d := p.Document(root, &Fetches{})
	d.Layout(geom.V2(Width, Height))

	return d
}

func TestAPagesRubyIsRubyAndNotADiv(t *testing.T) {
	d := laidOut(t, `<!DOCTYPE html>
<ruby id="ruby"><rb id="rb">base</rb><rp id="rp">(</rp><rt id="rt">over</rt><rtc id="rtc">under</rtc></ruby>`)

	displays := map[string]string{
		"ruby": "ruby",
		"rb":   "inline",
		"rp":   "none",
		"rt":   "ruby-text",
		"rtc":  "ruby-text",
	}
	for id, want := range displays {
		element := d.ByID(id)
		require.NotNil(t, element, id)

		display, _ := css.ComputedValue(d, element, "display")
		assert.Equal(t, id, element.TagName(), "the element built")
		assert.Equal(t, want, display, "the display of %s", id)
	}
}

func TestAnElementOfAnotherNameIsInlineAndTakesTheRulesOfItsName(t *testing.T) {
	d := laidOut(t, `<!DOCTYPE html>
<style>item { color: #008000 } div { color: #ff0000 }</style>
<item id="item">text</item>`)

	item := d.ByID("item")
	require.NotNil(t, item)
	display, _ := css.ComputedValue(d, item, "display")
	color, _ := css.ComputedValue(d, item, "color")
	assert.Equal(t, "item", item.TagName())
	assert.Equal(t, "inline", display)
	assert.Equal(t, "#008000", color)
}

func TestASheetInItsOwnLinksAddressIsRead(t *testing.T) {
	d := laidOut(t, `<!DOCTYPE html>
<link rel="stylesheet" href="data:text/css,p{color:%23008000}">
<p id="p">text</p>`)

	p := d.ByID("p")
	require.NotNil(t, p)
	color, _ := css.ComputedValue(d, p, "color")
	assert.Equal(t, "#008000", color)
}
