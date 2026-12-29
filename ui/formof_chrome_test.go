//go:build chrome

package ui_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
)

// tiedMarkup is the page tiedPage makes by hand.
const tiedMarkup = `<!doctype html><table id=table><form id=f><tbody id=body><tr><td id=cell>
	<input id=field name=n value=written required><button id=send name=b>Send</button>
	<button id=reset type=reset>Reset</button></table></form>
	<form id=g></form><div id=aside></div><table id=another></table>`

// TestATieIsAsInChrome holds the table of tieChanges, and what a tied field does, to Chrome's
// own reading of the page.
func TestATieIsAsInChrome(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, tiedMarkup)
	}))
	defer server.Close()
	page := uichrome.Open(t, server.URL, geom.V2(600, 400), 1)

	var read struct {
		Holds, Inside int
		Sent, Reset   string
		Names         []string
	}
	page.Eval(`(() => {
		const sent = new FormData(f).get("n");
		field.value = "typed";
		reset.click();
		return {
			Holds: f.elements.length, Inside: f.childNodes.length, Sent: sent, Reset: field.value,
			Names: [...f.elements].map(e => e.id),
		};
	})()`, &read)
	assert.Equal(t, 3, read.Holds)
	assert.Zero(t, read.Inside, "the form stands empty")
	assert.Equal(t, []string{"field", "send", "reset"}, read.Names)
	assert.Equal(t, "written", read.Sent)
	assert.Equal(t, "written", read.Reset)

	for _, c := range tieChanges() {
		page.Navigate(server.URL)
		var got string
		page.Eval(`(() => {
			const field = document.getElementById("field");
			`+c.script+`;
			return field.form ? field.form.id : "";
		})()`, &got)
		assert.Equal(t, c.want, got, c.name)
	}
}
