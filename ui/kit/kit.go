// Package kit is ember's components on ui: each is an element with a
// class, or a small composite where HTML has none, styled by the shared
// sheet Theme gives a Document. A component lives in its own file here, its
// rules beside it (button.go, button_look.go), or still as CSS in css/ under
// its number and name.
package kit

import (
	"embed"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lantervale/ember/ui"
)

//go:embed css/*.css images/*.png
var sheets embed.FS

// Theme is ember's look for a Document: the palette as CSS variables
// named as the old ember/ui's theme names them, then each component's rules.
func Theme() ui.DocumentOption {
	return ui.Stylesheet(themeFS(), "ember.css")
}

// looks are the components whose rules are written in Go, by the number and
// name a sheet of css/ would have.
func looks() map[string][]rule {
	return map[string][]rule{
		"09-button": buttonLook(),
		"10-check":  checkLook(),
	}
}

// look is kit's rules as one CSS text: the sheets of css/ and those written in
// Go, in the order of their names.
func look() string {
	texts := map[string]string{}
	for name, rules := range looks() {
		texts[name] = textOf(rules)
	}

	entries, err := fs.ReadDir(sheets, "css")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		var data []byte
		data, err = fs.ReadFile(sheets, path.Join("css", e.Name()))
		if err != nil {
			panic(err)
		}
		texts[strings.TrimSuffix(e.Name(), ".css")] = string(data)
	}

	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(texts)) {
		b.WriteString("/* " + name + " */\n" + texts[name] + "\n")
	}

	return b.String()
}

// themeFS is one sheet, ember.css, holding kit's look, and the pictures it
// names, under images/.
func themeFS() fs.FS {
	files := fstest.MapFS{"ember.css": {Data: []byte(look())}}
	pictures, err := fs.ReadDir(sheets, "images")
	if err != nil {
		panic(err)
	}
	for _, e := range pictures {
		name := path.Join("images", e.Name())
		var data []byte
		data, err = fs.ReadFile(sheets, name)
		if err != nil {
			panic(err)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	return files
}
