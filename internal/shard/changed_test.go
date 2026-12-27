package shard_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/shard"
)

func TestChangedNamesThePackagesWithChromeTestsADiffTouches(t *testing.T) {
	code := &fstest.MapFile{Data: []byte("package p\n")}
	chrome := &fstest.MapFile{Data: []byte("//go:build chrome\n\npackage p\n")}
	both := &fstest.MapFile{Data: []byte("//go:build chrome && gpu\n\npackage p\n")}
	module := fstest.MapFS{
		"ember.go":                        code,
		"css/css.go":                      code,
		"css/css_chrome_test.go":          chrome,
		"gpu/web_chrome_test.go":          chrome,
		"internal/cascade/cascade.go":     code,
		"internal/chrome/web_test.go":     chrome,
		"kit/cards_test.go":               chrome,
		"svg/chrome_test.go":              chrome,
		"ui/ui.go":                        code,
		"ui/pixels_test.go":               both,
		"ui/internal/pages/look.go":       code,
		"ui/internal/pages/m0/main.go":    code,
		"ui/layout/inline.go":             code,
		"ui/layout/inline_chrome.go":      code,
		"ui/layout/inline_chrome_test.go": chrome,
		"ui/layout/testdata/gen/main.go":  code,
		"ui/layout/testdata/a_test.go":    chrome,
		"ui/paint/paint.go":               code,
		"ui/paint/paint_test.go":          code,
	}
	roots := []string{"ui", "css", "kit", "svg"}

	tests := map[string]struct {
		files, want []string
	}{
		"nothing": {nil, nil},
		"two files of a package": {
			files: []string{"css/css.go", "css/parse.go"},
			want:  []string{"./css"},
		},
		"several packages, in order":  {[]string{"ui/ui.go", "svg/a.go", "css/css.go"}, []string{"./css", "./svg", "./ui"}},
		"a package its parent checks": {[]string{"ui/paint/paint.go"}, []string{"./ui"}},
		"the layout, which ui's pages check too": {
			files: []string{"ui/layout/inline.go", "ui/layout/inline_chrome_test.go"},
			want:  []string{"./ui", "./ui/layout"},
		},
		"a test of the layout": {[]string{"ui/layout/inline_chrome_test.go"}, []string{"./ui/layout"}},
		"the engine under ui": {
			files: []string{"internal/cascade/cascade.go", "internal/chrome/VERSION"},
			want:  []string{"./css", "./ui", "./ui/layout"},
		},
		"the engine and a package on it": {
			files: []string{"internal/draw/draw.go", "kit/button.go"},
			want:  []string{"./css", "./kit", "./ui", "./ui/layout"},
		},
		"the engine's own notes": {[]string{"internal/cascade/README.md"}, nil},
		"one outside the roots":  {[]string{"gpu/web_chrome_test.go", "ember.go", ".github/workflows/ci.yml"}, nil},
		"a fixture": {
			files: []string{"ui/layout/testdata/a.html", "ui/layout/testdata/gen/main.go"},
			want:  []string{"./ui/layout"},
		},
		"a page":                        {[]string{"ui/internal/pages/m0/main.go"}, []string{"./ui"}},
		"the pages' own package":        {[]string{"ui/internal/pages/look.go"}, []string{"./ui"}},
		"a file taken out":              {[]string{"ui/layout/gone.go", "ui/layout/gone/gone.go"}, []string{"./ui", "./ui/layout"}},
		"a page of the guide beside it": {[]string{"ui/layout/README.md"}, nil},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, shard.Changed(module, tt.files, roots))
		})
	}
}

func TestChangedCountsTheEngineOnlyForTheRootsAsked(t *testing.T) {
	module := fstest.MapFS{}
	files := []string{"internal/cascade/cascade.go"}

	assert.Equal(t, []string{"./ui", "./ui/layout"}, shard.Changed(module, files, []string{"ui", "svg"}))
}

func TestChangedNamesNoFolderAShellWouldRead(t *testing.T) {
	chrome := &fstest.MapFile{Data: []byte("//go:build chrome\n\npackage p\n")}
	module := fstest.MapFS{"ui/$(id)/a_test.go": chrome}

	assert.Empty(t, shard.Changed(module, []string{"ui/$(id)/a_test.go"}, []string{"ui"}))
}
