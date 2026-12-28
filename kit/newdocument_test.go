package kit_test

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func layOutDocument(t *testing.T, doc *ui.Document, nodes ...*ui.Node) {
	t.Helper()

	doc.Body().Append(nodes...)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	world := ember.New().AddEntities(win)
	world.RunFrames(2)
}

func screenNodes() []*ui.Node {
	title := kit.Label("Players")
	save := kit.Button("Save", kit.Primary())
	name := kit.TextInput("Ada", ui.ID("name"))
	row := kit.Row(name, save)
	text := html.P(ui.Text("A paragraph"))
	panel := kit.Panel(title, row, text)

	return []*ui.Node{panel, title, save, name, row, text}
}

func boxesOf(t *testing.T, doc *ui.Document, nodes []*ui.Node) []geom.Rect {
	t.Helper()

	var boxes []geom.Rect
	for _, node := range nodes {
		box, drawn := doc.BoxOf(node)
		require.True(t, drawn)
		boxes = append(boxes, box)
	}

	return boxes
}

func TestNewDocumentLooksAsTheEightLinesDo(t *testing.T) {
	written := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
	)
	made := kit.NewDocument()
	writtenNodes := screenNodes()
	madeNodes := screenNodes()

	layOutDocument(t, written, writtenNodes[0])
	layOutDocument(t, made, madeNodes[0])

	assert.Equal(t, boxesOf(t, written, writtenNodes), boxesOf(t, made, madeNodes))
	assert.Empty(t, made.Warnings())
}

func TestNewDocumentTakesTheProgramsOwnOptionsAfterItsLook(t *testing.T) {
	narrow := style.Sheet("narrow",
		style.Rule(selector.Tag("div"),
			style.Width(style.Px(50)),
		),
	)
	doc := kit.NewDocument(ui.Defaults(narrow))
	box := html.Div(ui.Text("in a div"))

	layOutDocument(t, doc, box)

	got, drawn := doc.BoxOf(box)
	require.True(t, drawn)
	assert.InDelta(t, 50, got.W, 0.01)
}
