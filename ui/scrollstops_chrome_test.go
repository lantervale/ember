//go:build chrome

package ui_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui/export"
)

// listState waits for the list to be still, then is what listedPage.state gives.
const listState = `new Promise(done => {
	const list = document.getElementById("list");
	let last = -1, still = 0;
	const wait = () => {
		const now = list.scrollLeft + list.scrollTop;
		still = now === last ? still + 1 : 0;
		last = now;
		if (still < 12) return requestAnimationFrame(wait);
		const at = document.activeElement;
		const scrolled = last ? " " + Math.round(list.scrollLeft) + " " + Math.round(list.scrollTop) : "";
		done((at === document.body ? "-" : at.id) + scrolled);
	};
	wait();
})`

func TestTabStopsAtAListAsInChrome(t *testing.T) {
	var page []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
	t.Cleanup(server.Close)
	page = []byte("<p>")
	chrome := uichrome.Open(t, server.URL, geom.V2(640, 480), 1)

	for _, c := range tabbedLists() {
		var written bytes.Buffer
		require.NoError(t, export.Write(&written, listed(true, c.list()).doc))
		page = written.Bytes()
		chrome.Navigate(server.URL)
		chrome.Eval(`document.getElementById("before").focus(); 1`, nil)

		var states []string
		for key := range strings.FieldsSeq(c.keys) {
			name, shifted := strings.CutPrefix(key, "Shift+")
			switch {
			case shifted:
				chrome.Key(name, uichrome.Shift)
			case name == "Home", name == "End":
				chrome.PageKey(name)
			default:
				chrome.Key(name, 0)
			}
			var state string
			chrome.Eval(listState, &state)
			states = append(states, state)
		}

		assert.Equal(t, c.want, strings.Join(states, ", "), c.name)
	}
}
