package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// A block that sets background's nine longhands reads back as the shorthand
// Chrome writes it (Chrome 158, asked for each block below): the initial
// values left out, none for a layer with nothing, the colour last, layers
// by their commas, a lone size with auto after it.
func TestABackgroundDeclaredByItsLonghandsReadsAsChromesShorthand(t *testing.T) {
	t.Parallel()
	initial := func(over map[string]string) []string {
		values := []string{"transparent", "none", "repeat", "0%", "0%", "auto", "scroll", "padding-box", "border-box"}
		for i, name := range properties.Shorthands[computed.ShortBackground] {
			if v, ok := over[name]; ok {
				values[i] = v
			}
		}

		return values
	}

	tests := map[string]struct {
		over map[string]string
		want string
	}{
		"everything initial": {nil, "none"},
		"a colour alone":     {map[string]string{"background-color": "red"}, "red"},
		"an image and a colour": {
			map[string]string{"background-image": `url("a.png")`, "background-color": "red"},
			`url("a.png") red`,
		},
		"the look's button, its position written out": {
			map[string]string{
				"background-color": "buttonface", "background-position-x": "0%", "background-position-y": "0%",
			},
			"buttonface",
		},
		"a centred cover, not repeated": {
			map[string]string{
				"background-image":      `url("a.png")`,
				"background-position-x": "center",
				"background-position-y": "center",
				"background-size":       "cover",
				"background-repeat":     "no-repeat",
			},
			`url("a.png") center center / cover no-repeat`,
		},
		"a lone size, auto after it, with the initial position": {
			map[string]string{"background-size": "10px", "background-repeat": "repeat-x"},
			"0% 0% / 10px auto repeat-x",
		},
		"a two-value size": {
			map[string]string{"background-position-x": "10px", "background-position-y": "20px", "background-size": "30px 40px"},
			"10px 20px / 30px 40px",
		},
		"the words written as their initial values are left out too": {
			map[string]string{"background-attachment": "scroll", "background-repeat": "repeat", "background-size": "auto"},
			"none",
		},
		"one box names both": {
			map[string]string{"background-origin": "content-box", "background-clip": "content-box"},
			"content-box",
		},
		"fixed in one box": {
			map[string]string{
				"background-attachment": "fixed", "background-origin": "border-box", "background-clip": "border-box",
			},
			"fixed border-box",
		},
		"two boxes": {
			map[string]string{"background-origin": "border-box", "background-clip": "padding-box"},
			"border-box padding-box",
		},
		"two layers, each with its own words, the colour on the last": {
			map[string]string{
				"background-image": `url("a.png"), url("b.png")`, "background-color": "red",
				"background-repeat": "repeat, no-repeat", "background-position-x": "10px, 0%",
				"background-position-y": "20px, 0%", "background-size": "auto, auto",
				"background-attachment": "scroll, scroll", "background-origin": "padding-box, padding-box",
				"background-clip": "border-box, border-box",
			},
			`url("a.png") 10px 20px, url("b.png") no-repeat red`,
		},
		"two layers, the colour on the last": {
			map[string]string{
				"background-image": `url("a.png"), none`, "background-color": "red", "background-repeat": "repeat, repeat",
				"background-position-x": "0%, 0%", "background-position-y": "0%, 0%", "background-size": "auto, auto",
				"background-attachment": "scroll, scroll", "background-origin": "padding-box, padding-box",
				"background-clip": "border-box, border-box",
			},
			`url("a.png"), red`,
		},
		"layers of unequal counts make no shorthand": {
			map[string]string{"background-image": `url("a.png"), none`},
			"",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, backgroundDeclaredText(initial(test.over)))
		})
	}
}

func TestTopLevelCommasLeaveThoseInsideFunctionsAndStrings(t *testing.T) {
	t.Parallel()

	parts := topLevelCommas(`url("a, b.png"), rgb(1, 2, 3) , none`)

	assert.Equal(t, []string{`url("a, b.png")`, "rgb(1, 2, 3)", "none"}, parts)
	assert.Equal(t, []string{"none"}, topLevelCommas("none"))
}
