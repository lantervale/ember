package ui

import (
	"testing"

	"github.com/lantervale/ember/ui/css"
)

func TestAStyleIsRead(t *testing.T) {
	if css.Parse("a").Text != "a" {
		t.Fail()
	}
}
