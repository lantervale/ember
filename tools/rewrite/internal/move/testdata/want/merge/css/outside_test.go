package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/chrome"
)

func TestAStyleIsGiven(t *testing.T) {
	n := &ui.Node{}
	css.SetStyle(n, css.Parse("a"))
	if n.Style != "a" || !chrome.Like(n.Style) {
		t.Fail()
	}
}
