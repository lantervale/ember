package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
)

// What Chrome 158 keeps of each will-change, "" where it refuses it.
func TestWillChangeIsReadAsChromeReadsIt(t *testing.T) {
	t.Parallel()

	for declared, want := range map[string]string{
		"auto":                 "auto",
		"transform":            "transform",
		"Transform, OPACITY":   "Transform, OPACITY",
		"transform, nonsense":  "transform, nonsense",
		"transform, transform": "transform, transform",
		"scroll-position":      "scroll-position",
		"--x":                  "--x",
		"auto, transform":      "",
		"will-change":          "",
		"all":                  "",
		"none":                 "",
		"inherit, top":         "",
		"top, revert-rule":     "",
		"transform transform":  "",
		"transform,":           "",
		"1px":                  "",
	} {
		declarations, warnings := css.ParseInline("will-change: " + declared)
		if want == "" {
			assert.Empty(t, declarations, declared)
			assert.NotEmpty(t, warnings, declared)

			continue
		}
		require.Len(t, declarations, 1, declared)
		assert.Equal(t, want, css.SpecifiedOf(declarations[0]), declared)

		sheet, _ := css.Parse("t.css", "p { will-change: "+declared+" }")
		assert.Equal(t, want, computedUnder(sheet, "will-change"), declared)
	}
}
