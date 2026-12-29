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

// whoseMarkup is the page newWhosePage makes by hand.
const whoseMarkup = `<!doctype html><body><form id=outer><input id=field></form><form id=other></form></body>`

// TestAFieldsFormIsAsInChrome holds the table of whoseCases to Chrome.
func TestAFieldsFormIsAsInChrome(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, whoseMarkup)
	}))
	defer server.Close()
	page := uichrome.Open(t, server.URL, geom.V2(600, 400), 1)

	for _, c := range whoseCases() {
		page.Navigate(server.URL)
		var got string
		page.Eval(`(() => {
			const [field, outer, other] = ["field", "outer", "other"].map(id => document.getElementById(id));
			`+c.script+`;
			return field.form ? field.form.id : "";
		})()`, &got)

		assert.Equal(t, c.want, got, c.name)
	}
}
