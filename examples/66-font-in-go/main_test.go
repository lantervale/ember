package main

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func widthOfTitle(t *testing.T, doc *ui.Document) float32 {
	t.Helper()

	win := platform.NewWindow(platform.Size(480, 120))
	win.Add(doc)
	ember.New().AddEntities(win).RunFrames(3)

	box, drawn := doc.BoxOf(doc.ByID("title"))
	require.True(t, drawn)

	return box.W
}

func TestTheTitleIsSetInTheFontTheProgramHolds(t *testing.T) {
	inGo := widthOfTitle(t, newDocument())

	plain := kit.NewDocument()
	title := kit.Label(
		"Hello, Silkscreen",
		ui.ID("title"),
		ui.Styled(style.FontSize(style.Px(28))),
	)
	plain.Body().Append(kit.Panel(kit.Padding(16), title))
	inDefault := widthOfTitle(t, plain)

	assert.NotEqual(t, inDefault, inGo)
}

func TestTheFontFileIsReadWithoutAWarning(t *testing.T) {
	doc := newDocument()

	widthOfTitle(t, doc)

	assert.Empty(t, doc.Warnings())
}
