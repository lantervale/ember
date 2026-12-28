//go:build chrome

package reftest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui/internal/reftest"
)

const foreignPage = `<?xml version="1.0"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:x="urn:x">
<body><p style="font-family: monospace">text</p><div><span>plain</span></div><x:thing>foreign</x:thing></body>
</html>`

func TestTheMonospaceFaceLeavesTheStyleOfElementsAlone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xhtml+xml")
		_, _ = w.Write([]byte(foreignPage))
	}))
	t.Cleanup(srv.Close)
	s := uichrome.Open(t, srv.URL+"/page.xhtml", geom.V2(200, 100), 1)

	s.Eval(reftest.MonospaceFace, nil)

	var family string
	s.Eval(`getComputedStyle(document.querySelector('p')).fontFamily`, &family)
	if family == "monospace" {
		t.Error("the monospace paragraph was left in monospace")
	}
	var styled bool
	s.Eval(`document.querySelector('div').hasAttribute('style')`, &styled)
	if styled {
		t.Error("an element without a style attribute was given one, which [style] selectors match")
	}
}
