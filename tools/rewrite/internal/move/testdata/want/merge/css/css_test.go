package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

func TestAStyleIsKept(t *testing.T) {
	n := &ui.Node{}
	css.SetStyle(n, css.Parse("a"))
	if css.StyleOf(n) != css.Inspect(css.Parse("a")) {
		t.Fail()
	}
}
