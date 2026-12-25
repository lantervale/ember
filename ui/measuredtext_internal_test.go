package ui

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

func TestADocumentKeepsTheMeasuredTextTheProgramSays(t *testing.T) {
	KeepMeasuredText(0)
	defer KeepMeasuredText(DefaultKeptMeasuredText)
	none := usualDocument()
	none.Body().Append(P(Text("a word measured")))
	none.Layout(geom.V2(300, 200))

	KeepMeasuredText(DefaultKeptMeasuredText)
	some := usualDocument()
	some.Body().Append(P(Text("a word measured")))
	some.Layout(geom.V2(300, 200))

	if kept := none.fonts.MeasuresKept(); kept != 0 {
		t.Errorf("told to keep none, %d kept", kept)
	}
	if kept := some.fonts.MeasuresKept(); kept == 0 {
		t.Error("by default the words measured are kept")
	}
}
