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

// TestTheCaseOfNamesIsThePagesInChrome holds TestTheCaseOfNamesIsThePages to Chrome: one element
// goes between a page of HTML and a frame of XHTML in it.
func TestTheCaseOfNamesIsThePagesInChrome(t *testing.T) {
	const style = "<style>" + asksResult + "</style>"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/xml" {
			w.Header().Set("Content-Type", "application/xhtml+xml")
			fmt.Fprint(w, `<html xmlns="http://www.w3.org/1999/xhtml"><head>`+style+`</head><body></body></html>`)

			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html>`+style+`<body><iframe id="frame" src="/xml"></iframe></body>`)
	}))
	defer server.Close()
	page := uichrome.Open(t, server.URL, geom.V2(600, 400), 1)

	var got []string
	page.Eval(`(() => {
		const xml = document.getElementById("frame").contentDocument;
		const moved = document.createElement("div");
		moved.setAttributeNS(null, "RESULT", "exact");
		moved.setAttributeNS(null, "result", "lower");

		return [xml, document, xml].map(page => {
			page.body.append(moved);
			return page.defaultView.getComputedStyle(moved, "::before").content;
		});
	})()`, &got)

	assert.Equal(t, []string{`"exact"`, `"lower"`, `"exact"`}, got)
}
