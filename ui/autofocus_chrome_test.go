//go:build chrome

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// drawnTwice waits for Chrome to have drawn: it gives autofocus as it draws.
const drawnTwice = `new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done)))`

// openedInChrome is the page of nodes open in Chrome at fragment, "" for its top.
func openedInChrome(t *testing.T, fragment string, nodes ...*ui.Node) *uichrome.Session {
	t.Helper()
	srv, _ := uichrome.Serve(t, usualPage(nodes...), nil, 0)

	return uichrome.Open(t, srv.URL+fragment, geom.V2(400, 300), 1)
}

// chromesFocus is the id of the element that has the focus in s, "" for none.
func chromesFocus(s *uichrome.Session) string {
	var id string
	s.Eval(drawnTwice, nil)
	s.Eval(`document.activeElement.id`, &id)

	return id
}

func TestAPageLoadedGivesItsAutofocusTheFocusAsChrome(t *testing.T) {
	for _, c := range autofocusPages() {
		t.Run(c.name, func(t *testing.T) {
			s := openedInChrome(t, "", c.nodes()...)

			assert.Equal(t, c.want, chromesFocus(s))
		})
	}
}

// TestChromeGivesAPagesAutofocusOnce asks Chrome what autofocus_test.go holds ember to.
func TestChromeGivesAPagesAutofocusOnce(t *testing.T) {
	const later = `document.body.insertAdjacentHTML("beforeend", '<input id="later" autofocus>')`
	words := func() *ui.Node { return html.P(ui.ID("place"), ui.Text("Words")) }

	for _, c := range []struct {
		name     string
		fragment string
		nodes    []*ui.Node
		script   string
		want     string
	}{
		{
			name:   "one more, once the first was left",
			nodes:  []*ui.Node{html.Input(ui.ID("first"), asksFocus())},
			script: `document.activeElement.blur(); ` + later,
		},
		{
			name:   "one that comes later, the page having none",
			nodes:  []*ui.Node{words()},
			script: later,
			want:   "later",
		},
		{
			name:   "one hidden as the page loaded",
			nodes:  []*ui.Node{html.Div(ui.ID("box"), ui.Attr("style", "display: none"), html.Input(asksFocus()))},
			script: `document.getElementById("box").style.display = "block"`,
		},
		{
			name:   "one that comes while another has the focus",
			nodes:  []*ui.Node{html.Input(ui.ID("typed"))},
			script: `document.getElementById("typed").focus(); ` + later,
			want:   "typed",
		},
		{
			name:     "a page opened at a place in it",
			fragment: "#place",
			nodes:    []*ui.Node{words()},
			script:   later,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := openedInChrome(t, c.fragment, c.nodes...)
			chromesFocus(s)
			s.Eval(c.script+`; null`, nil)

			assert.Equal(t, c.want, chromesFocus(s))
		})
	}
}

// TestOnlyAnAAndAnAreaAreLinksAsInChrome gives an href to elements of each kind that may be
// written with one.
func TestOnlyAnAAndAnAreaAreLinksAsInChrome(t *testing.T) {
	s := openedInChrome(t, "", html.P(ui.Text("Words")))
	var links []string

	s.Eval(`["a", "area", "div", "link", "base", "button", "x-link"].filter(name => {
		const n = document.createElement(name);
		n.setAttribute("href", "#x");
		return n.matches(":link") && n.matches(":any-link");
	})`, &links)

	assert.Equal(t, []string{"a", "area"}, links)
}
