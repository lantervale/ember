package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramWithoutTheLanguageWritesNoImageText(t *testing.T) {
	t.Parallel()

	assert.Empty(t, noImageWriter{}.Text(&ctx{}, values.Image{Kind: values.ImageAddress, Address: "a.png"}))
}

// stampWriter writes every image as one word.
type stampWriter struct{ word string }

func (w stampWriter) Text(ImageElement, values.Image) string { return w.word }

// The families read the plug when an image is computed, not when their table
// is built: a writer plugged in later is the one that writes.
func TestTheImageTextIsWrittenByTheWriterPluggedInAtComputeTime(t *testing.T) {
	was := ImageWriterPlug
	defer func() { ImageWriterPlug = was }()
	background := style.BackgroundImage(style.Picture("a.png"))
	border := style.BorderImageSource(style.Picture("b.png"))

	ImageWriterPlug = stampWriter{word: "stamped"}
	resolved := Resolve(Element{}, &background, &border)

	require.Len(t, resolved.BackgroundImages, 1)
	assert.Equal(t, "stamped", resolved.BackgroundImages[0].Text)
	assert.Equal(t, "stamped", resolved.BorderImage.Text)
}
