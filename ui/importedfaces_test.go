package ui_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestAnImportedSheetsFontFaceIsAskedForByTheTextNamingIt(t *testing.T) {
	release := make(chan struct{})
	sheets := func(_, _ string) ([]byte, error) {
		<-release

		return []byte("@font-face { font-family: Later; src: url(later.ttf); }"), nil
	}
	fonts := func(_, _ string) ([]byte, error) { return gomono.TTF, nil }
	d := usual.Document(ui.FetchFonts(usual.NoneHeld(fonts)), css.FetchSheets(sheets),
		css.CSS(`@import "later.css"; span { font: 20px Later, sans-serif }`))
	text := html.Span(ui.Text("iiii"))
	d.Body().Append(html.P(text))
	size := geom.V2(800, 600)
	d.Layout(size)
	narrow, _ := d.BoxOf(text)
	require.Equal(t, 1, d.SheetsLoading(), "the import is on its way")

	close(release)
	require.Eventually(t, func() bool {
		d.Layout(size)
		landed := d.SheetsLoading() == 0 && d.FontsLoading() == 0
		wide, _ := d.BoxOf(text)

		return landed && wide.W > narrow.W
	}, 5*time.Second, time.Millisecond, "the text never took the imported face")

	wide, _ := d.BoxOf(text)
	assert.InDelta(t, 48, wide.W, 0.5, "four i in Go Mono at 20px")
}
