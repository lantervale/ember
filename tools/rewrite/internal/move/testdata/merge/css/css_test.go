package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	uicss "github.com/lantervale/ember/ui/css"
)

func TestAStyleIsKept(t *testing.T) {
	n := &ui.Node{}
	css.SetStyle(n, uicss.Parse("a"))
	if css.StyleOf(n) != uicss.Inspect(css.Parse("a")) {
		t.Fail()
	}
}
