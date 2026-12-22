package ui_test

import (
	"testing"

	"github.com/lantervale/ember/ui"
)

func TestOutside(t *testing.T) {
	if ui.Div() == nil {
		t.Fatal("no element")
	}
}
