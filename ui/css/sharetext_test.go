package css //nolint:testpackage // reads the initial style

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// An element whose rules set no inherited longhand shares its parent's
// text group; one that sets one owns a copy, and reads from it what it
// did not set (decision 0285).
func TestAnElementSettingNoInheritedLonghandSharesItsParentsTextGroup(t *testing.T) {
	sharing := with(el(dom.Span, "sharing"), dom.NewText("shares"))
	owning := with(el(dom.Span, "owning"), dom.NewText("owns"))
	parent := with(el(dom.Div, "parent"), sharing, owning)
	root := page(parent)
	sheets := []*Sheet{sheet(t, `
#parent {
	color: #f00;
	font-size: 20px;
}

#sharing {
	margin: 3px;
}

#owning {
	font-weight: bold;
}
`)}
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, sheets)

	ps, ss, os := styleOf(parent), styleOf(sharing), styleOf(owning)
	if !ss.SharesText() || ss.Text != ps.Text {
		t.Errorf("#sharing holds a text group of its own")
	}
	if os.SharesText() || os.Text == ps.Text {
		t.Errorf("#owning shares its parent's text group")
	}
	if ss.Margin.Top != computed.Px(3) || ss.Color != ps.Color || ss.Font.Size != 20 {
		t.Errorf("#sharing: margin %v, color %v, font size %v", ss.Margin.Top, ss.Color, ss.Font.Size)
	}
	if os.Font.Weight != 700 || os.Color != ps.Color || os.Font.Size != 20 {
		t.Errorf("#owning: weight %v, color %v, font size %v", os.Font.Weight, os.Color, os.Font.Size)
	}
	if ps.Font.Weight != 400 {
		t.Errorf("the parent's weight is %v: a child wrote its text group", ps.Font.Weight)
	}
}

// The initial style, whose text group the root starts from, is never
// written.
func TestTheInitialStyleIsNeverWritten(t *testing.T) {
	page, sheet := article(6)
	root, _ := pageOf(t, page)
	s, warns := Parse("article.css", sheet)
	if len(warns) > 0 {
		t.Fatal(warnings(warns))
	}
	tr := NewTransitions()
	tr.BrowserSheets()
	tr.SetMedia(Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(root, []*Sheet{s})

	if fresh := initialStyle(); !fresh.Equal(initial) {
		t.Fatalf("the initial style was written: %s", differing(fresh, initial))
	}
}
