//go:build chrome

package css_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
)

// transitionNameRead is what Chrome says of a declaration on an element that grows.
type transitionNameRead struct {
	Computed string   `json:"computed"`
	Moving   []string `json:"moving"`
}

// Chrome keeps a name no property has, and moves nothing by it.
func TestATransitionsNamesAreThoseOfChrome(t *testing.T) {
	texts := []string{
		"transition-property: one",
		"transition-property: ONE, WIDTH",
		"transition-property: ALL, INVALID, SYNTAX, SRC",
		"transition-property: one, height",
		"transition-property: one, none",
		"transition-property: default",
		"transition: one 1s linear",
		"transition: one 1s, width 1s",
		"transition: none 1s, width 1s",
		"--p: one; transition-property: var(--p)",
	}
	asked, err := json.Marshal(texts)
	require.NoError(t, err)

	var want []transitionNameRead
	ask(t, geom.V2(400, 300), `
return `+string(asked)+`.map(text => {
	const box = document.createElement("div");
	box.style.cssText = "width: 10px; height: 10px; transition-duration: 1s; " + text;
	document.body.appendChild(box);
	const computed = getComputedStyle(box).transitionProperty;
	box.style.width = "110px";
	box.style.height = "110px";
	const moving = box.getAnimations().map(running => running.transitionProperty);
	return {
		computed: computed,
		moving: moving.sort(),
	};
});`, &want)
	require.Len(t, want, len(texts))

	for i, text := range texts {
		doc, card, moving := grown(t, text)
		reads, _ := css.ComputedValue(doc, card, "transition-property")

		assert.Equal(t, want[i].Computed, reads, text)
		assert.ElementsMatch(t, want[i].Moving, moving, text)
	}
}
