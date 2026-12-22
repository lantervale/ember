package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui"
)

func TestALabelNamingALabelNamesNothing(t *testing.T) {
	self := ui.Label(ui.ID("self"), ui.For("self"), ui.Text("Self"))
	first := ui.Label(ui.ID("first"), ui.For("second"), ui.Text("First"))
	second := ui.Label(ui.ID("second"), ui.For("first"), ui.Text("Second"))
	l := liveDoc(t, self, first, second)

	l.clickAt(self)
	l.clickAt(first)

	assert.Empty(t, l.clicks)
}
