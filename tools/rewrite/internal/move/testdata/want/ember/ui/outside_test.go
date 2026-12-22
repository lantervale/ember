package ui_test

import (
	"testing"

	"github.com/lantervale/ember/html"
)

func TestOutside(t *testing.T) {
	if html.Div() == nil {
		t.Fatal("no element")
	}
}
