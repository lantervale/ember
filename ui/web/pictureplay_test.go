package web_test

import (
	"maps"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/animated"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// playedOut reports whether a Document that has shown the picture file for
// ten seconds still asks its window for frames.
func playedOut(file []byte, play ui.PicturePlay) bool {
	win := platform.NewWindow(platform.Size(100, 100), platform.FramesOnDemand())
	doc := usual.Document(
		ui.Images(fstest.MapFS{"moving": {Data: file}}),
		ui.AnimatedPictures(play),
	)
	doc.Body().Append(html.Img(ui.Attr("src", "moving")))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(600)
	win.TakeFrameRequest()

	w.RunFrames(1)
	asked, _ := win.TakeFrameRequest()

	return asked
}

func TestAGIFAndAWebPThatLoopRestOnceTheDocumentHasThemPlayOnceOrNever(t *testing.T) {
	looping := map[string][]byte{}
	files := animatedGIFs(t)
	maps.Copy(files, animatedWebPs())
	for name, data := range files {
		pic, err := animated.Decode(data)
		require.NoError(t, err)
		if pic != nil && pic.Moves() && pic.Plays == 0 {
			looping[name] = data
		}
	}
	require.Contains(t, looping, "left", "a GIF")
	require.Contains(t, looping, "blended", "a WebP")

	for name, data := range looping {
		t.Run(name, func(t *testing.T) {
			assert.True(t, playedOut(data, ui.PlayNormally), "it loops")
			assert.False(t, playedOut(data, ui.PlayOnce))
			assert.False(t, playedOut(data, ui.PlayNever))
		})
	}
}
