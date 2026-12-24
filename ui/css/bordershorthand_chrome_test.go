//go:build chrome

package css_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/css"
)

// borderBlocks are borders set as shorthands, side by side and longhand by longhand.
//
//nolint:gochecknoglobals // a test's table
var borderBlocks = []string{
	"border: 1px solid red",
	"border: 1px solid",
	"border: solid",
	"border: none",
	"border: 0",
	"border: medium none currentcolor",
	"border: 2px inset currentcolor",
	"border: inherit",
	"border: initial",
	"border-width: 1px; border-style: solid; border-color: red; border-image: none",
	"border-width: 1px; border-style: solid; border-color: currentcolor; border-image: none",
	"border-width: medium; border-style: solid; border-color: currentcolor; border-image: none",
	"border-width: 0px; border-style: none; border-color: currentcolor; border-image: none",
	"border-width: 1px; border-style: solid; border-color: red",
	"border-width: 1px 2px; border-style: solid; border-color: red; border-image: none",
	"border: 1px solid red; border-left-color: blue",
	"border: 1px solid red; border-top: none",
	"border: 1px solid red; border-image: url(a.png) 30",
	"border: 1px solid red; border-image-slice: 30",
	"border-top: 1px solid",
	"border-top-width: 1px; border-top-style: solid; border-top-color: currentcolor",
	"border-top-width: medium; border-top-style: none; border-top-color: red",
}

// borderRead is what Chrome answers for a shorthand, and for its longhands.
type borderRead struct {
	Shorthand string   `json:"shorthand"`
	Longhands []string `json:"longhands"`
}

// TestABorderIsWrittenFromItsLonghandsAsInChrome gives the writer the longhands Chrome
// declares, and compares the shorthand with the one Chrome writes.
func TestABorderIsWrittenFromItsLonghandsAsInChrome(t *testing.T) {
	names := []string{"border", "border-top"}
	longhands := make([][]string, len(names))
	for i, name := range names {
		longhands[i] = css.LonghandsOf(name)
	}

	blocks, err := json.Marshal(borderBlocks)
	require.NoError(t, err)
	shorthands, err := json.Marshal(names)
	require.NoError(t, err)
	parts, err := json.Marshal(longhands)
	require.NoError(t, err)

	var want [][]borderRead
	ask(t, geom.V2(400, 300), `
const names = `+string(shorthands)+`, parts = `+string(parts)+`;
return `+string(blocks)+`.map(block => {
	const e = document.createElement("div");
	document.body.appendChild(e);
	e.style.cssText = block;
	return names.map((name, i) => ({
		shorthand: e.style.getPropertyValue(name),
		longhands: parts[i].map(part => e.style.getPropertyValue(part)),
	}));
});`, &want)

	for i, block := range borderBlocks {
		for n, name := range names {
			read := want[i][n]
			got := css.ShorthandOf(name, read.Longhands)
			assert.Equal(t, read.Shorthand, got, "%s of %q, from %q", name, block, read.Longhands)
		}
	}
}

// TestAnIndentOfZeroIsDeclaredAsInChrome compares what a declaration block says of a
// text-indent of 0.
func TestAnIndentOfZeroIsDeclaredAsInChrome(t *testing.T) {
	for _, declared := range []string{"0", "0 hanging", "each-line 0"} {
		var want string
		ask(t, geom.V2(400, 300), `
const e = document.createElement("div");
e.style.textIndent = "`+declared+`";
return e.style.textIndent;`, &want)

		longhands := longhandsOf(t, "text-indent: "+declared)
		require.Len(t, longhands, 1)
		assert.Equal(t, want, longhands[0].Value)
	}
}
