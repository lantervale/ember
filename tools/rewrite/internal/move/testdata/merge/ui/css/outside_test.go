package css_test

import (
	"testing"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/chrome"
)

func TestAStyleIsGiven(t *testing.T) {
	n := &ui.Node{}
	embercss.SetStyle(n, css.Parse("a"))
	if n.Style != "a" || !chrome.Like(n.Style) {
		t.Fail()
	}
}
