package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAContextDrawnAgainTwiceAfterAScrollStaysInItsPlace hovers a link of a stacking context
// and leaves it, again and again, after a scroll that placed the page and with another
// between: each draws the context again alone, held to a whole paint.
func TestAContextDrawnAgainTwiceAfterAScrollStaysInItsPlace(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		p { margin: 0; height: 60px; }
		.card { position: relative; z-index: 0; height: 60px; background: #ddd; }
		.inner { position: relative; z-index: 1; margin: 5px; background: #eee; }
		.cut { overflow: hidden; border-radius: 8px; height: 40px; }
		.turned { transform: rotate(4deg) translateX(9px); }
		.sticky { position: sticky; top: 10px; }
		.tall { height: 300px; }
		.tall .sticky, .sticky.held { top: 150px; }
		.tall a { display: block; height: 60px; }
		.fixed { position: fixed; top: 80px; left: 20px; width: 200px; }
		.list { overflow: auto; height: 120px; }
		a:hover { color: red; }
	`
	for name, c := range map[string]struct {
		round []string // the elements round the link, the outermost first
		inner bool     // the box that scrolls is the list
	}{
		"a card":                                 {round: []string{"card"}},
		"a card in a card":                       {round: []string{"card", "inner"}},
		"a clip in a card":                       {round: []string{"card", "cut"}},
		"a card in a clip":                       {round: []string{"cut", "card"}},
		"a card under a transform":               {round: []string{"turned", "card"}},
		"a transform in a card":                  {round: []string{"card", "turned"}},
		"a clip and a card in a card":            {round: []string{"card", "cut", "inner"}},
		"a sticky box":                           {round: []string{"card sticky"}},
		"a sticky box, turned with its holder":   {round: []string{"tall turned", "card sticky"}},
		"a sticky box in two turned ones":        {round: []string{"tall turned", "tall turned", "card sticky"}},
		"a card in a sticky box in a turned one": {round: []string{"tall turned", "card sticky", "inner"}},
		"a turned card in a sticky box, turned":  {round: []string{"tall turned", "card sticky", "turned", "inner"}},
		"a card in a turned box in a sticky one": {round: []string{"tall", "card sticky", "turned", "inner"}},
		"a sticky box in a sticky one, turned":   {round: []string{"tall turned", "tall sticky", "turned", "card sticky"}},
		"a sticky box that is held":              {round: []string{"card sticky held"}},
		"a card in a sticky box":                 {round: []string{"card sticky", "inner"}},
		"a fixed box":                            {round: []string{"card fixed"}},
		"a card in a fixed box":                  {round: []string{"card fixed", "inner"}},
		"a card in a list":                       {round: []string{"list", "card"}, inner: true},
		"a list in a card":                       {round: []string{"card", "list", "inner"}, inner: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
			doc := usualDocument(ScrollingViewport(), sheetText(sheet))
			for range 3 {
				doc.Body().Append(P(Text("before")))
			}
			link := A(Text("a link in it"))
			into, scroller := doc.Body(), doc.HTML()
			for _, class := range c.round {
				held := Div(Attr("class", class))
				into.Append(held)
				into = held
				if class == "list" {
					scroller = held
					held.Append(P(Text("in the list")))
				}
			}
			into.Append(link)
			if c.inner {
				scroller.Append(P(Text("more")), P(Text("more")), P(Text("more")))
			}
			for range 20 {
				doc.Body().Append(P(Text("after")))
			}
			win := platform.NewWindow(platform.Size(300, 260))
			win.Add(doc)
			w := ember.New().AddEntities(win)
			away := geom.V2(290, 250)
			win.Input().SetMouse(away)
			w.RunFrames(3)
			hover := func() {
				hoverOver(win, link)
				w.RunFrames(2)
				win.Input().SetMouse(away)
				w.RunFrames(2)
			}

			ScrollTo(doc, doc.HTML(), geom.V2(0, 70))
			w.RunFrames(2)
			hover()
			hover()
			ScrollTo(doc, scroller, geom.V2(0, 30))
			w.RunFrames(2)
			hover()
			ScrollTo(doc, doc.HTML(), geom.V2(0, 100))
			w.RunFrames(2)
			hover()
			hover()

			assert.Positive(t, rebuiltIn(w), "a change was drawn again alone")
		})
	}
}
