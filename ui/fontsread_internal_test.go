package ui

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/style"
)

// TestTheFontsReadAreToldAsAPageDrawsInOneMore has a page set text in a font of the program's, which
// is read once to measure the text and once to draw it.
func TestTheFontsReadAreToldAsAPageDrawsInOneMore(t *testing.T) {
	files := fstest.MapFS{"mono.ttf": {Data: draw.MonoTTF()}}
	page := func(family string) *Document {
		d := usualDocument(FontFace("one more", files, "mono.ttf"))
		d.Body().Append(P(Styled(style.FontFamily(family)), Text("a line of text")))
		win := platform.NewWindow(platform.Size(200, 100))
		win.Add(d)
		ember.New().AddEntities(win).RunFrames(3)

		return d
	}

	without := statsNamed(page("serif").Caches(), "fonts read")
	require.NotNil(t, without)
	with := statsNamed(page("one more").Caches(), "fonts read")

	assert.Positive(t, without.Entries, "every page reads some")
	assert.GreaterOrEqual(t, with.Entries, without.Entries+2, "it is read to measure, and to draw")
	assert.Greater(t, with.Bytes, without.Bytes+5000, "where each glyph is, at the least")
}

func TestTheTablesThatMeasuringAndDrawingShareAreCountedOnce(t *testing.T) {
	d := usualDocument()
	face := d.fonts.Face(computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400})
	drawn := d.pageFonts.drawFace(face, d.fonts.Pixels())

	apart := drawn.Held(nil)
	shared := drawn.Held(face.Layout())

	assert.Less(t, shared, apart)
	stats := fontsRead{d}.Stats()
	assert.Equal(t, d.fonts.Held().Bytes+shared, stats.Bytes)
}
