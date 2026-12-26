package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/automation"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
)

func TestARangeSetWithoutInputIsPaintedAgain(t *testing.T) {
	sets := map[string]func(doc *Document, auto *automation.Automation, n *Node){
		"by the program": func(doc *Document, _ *automation.Automation, n *Node) {
			doc.SetValue(n, "20")
		},
		"by automation": func(_ *Document, auto *automation.Automation, _ *Node) {
			auto.Queue("volume", automation.ActSet, 20.0)
		},
	}
	for name, set := range sets {
		t.Run(name, func(t *testing.T) {
			checked(t)
			n := Input(ID("volume"), Type("range"))
			doc := usualDocument()
			doc.Body().Append(n)
			win := platform.NewWindow(platform.Size(200, 100))
			win.Add(doc)
			auto := automation.New(automation.Recording())
			w := ember.New(ember.Automation(auto)).AddEntities(win)
			w.RunFrames(3)

			set(doc, auto, n)
			w.RunFrames(3)

			assert.Equal(t, "20", doc.Value(n))
		})
	}
}
