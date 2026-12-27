package reftest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
)

func TestAPagesRubyIsRubyAndNotADiv(t *testing.T) {
	const page = `<!DOCTYPE html>
<ruby id="ruby"><rb id="rb">base</rb><rp id="rp">(</rp><rt id="rt">over</rt><rtc id="rtc">under</rtc></ruby>`
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "ruby.html"), []byte(page), 0o600))

	p, err := ReadPage(root, "ruby.html")
	require.NoError(t, err)
	d := p.Document(root, &Fetches{})
	d.Layout(geom.V2(Width, Height))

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
		assert.Equal(t, id, element.Tag().String(), "the element built")
		assert.Equal(t, want, display, "the display of %s", id)
	}
}
