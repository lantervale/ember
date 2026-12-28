//go:build chrome

package uichrome

import (
	"encoding/json"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// StylesFocused is StylesAfter for a script that gives an element the focus. A page
// Chrome prints once matches :focus only while its window is active, which comes late
// on a loaded machine (#1279), and the printed page cannot wait for it: its virtual
// time runs out at once. So the page is driven instead, told it has the focus as the
// pointer tests' pages are (Open), and its styles are read once the fonts are ready
// and script has run. The session keeps its Chrome slot until the test ends: a test
// makes this its one Chrome call.
func StylesFocused(t testing.TB, d *ui.Document, size geom.Vec2, props []string,
	script string) []map[string]string {
	t.Helper()
	names, err := json.Marshal(props)
	if err != nil {
		t.Fatal(err)
	}
	srv, _ := Serve(t, d, nil, 0)
	s := Open(t, srv.URL, size, 1)

	var styles []map[string]string
	s.Eval(`document.fonts.ready.then(() => {
	`+stylesRead(names, script)+`
	return styles;
})`, &styles)

	return styles
}
