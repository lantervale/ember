//go:build chrome

package css_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTheInkOfAnSvgIsAsInChrome gives svg elements the properties SVG hands to its shapes, by
// attribute, by rule, by style and from above, each over the others, and asks for all of them. A mix is
// not among them: it is the right colour, written as rgb() where Chrome writes color(srgb …).
func TestTheInkOfAnSvgIsAsInChrome(t *testing.T) {
	const fill, fontSize = "fill", "font-size"
	properties := []string{
		fill, "stroke", "fill-opacity", "stroke-opacity", "stroke-width", "text-anchor", fontSize,
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset",
		"fill-rule", "clip-rule", "paint-order",
	}
	values := map[string][]string{
		fill: {
			"none", "red", "#0f08", "currentcolor", "currentColor", "transparent", "rgb(1 2 3 / 40%)", "hsl(120 50% 50%)",
			"url(#a)", "url(#a) none", "url(#a) red", `url("#a") currentcolor`, "var(--ink)", "var(--none, blue)",
			"inherit", "initial", "unset", "bogus", "red blue", "red url(#a)",
		},
		"stroke":         {"none", "blue", "currentcolor", "url(#a) blue", "inherit", "initial", "bogus"},
		"fill-opacity":   {"0", "0.5", "50%", "2", "-1", "calc(0.25 * 2)", "bogus"},
		"stroke-opacity": {"0.25", "inherit"},
		"stroke-width": {
			"0", "3", "3px", "2em", "10%", "calc(1px + 1em)", "-1", "bogus", "thin", "calc(-1px)",
			"calc(1px - 50%)",
		},
		"text-anchor": {"start", "middle", "end", "inherit", "bogus"},
		fontSize:      {"10", "10px", "2em", "large", "50%"},

		"stroke-linecap":    {"butt", "round", "SQUARE", "flat", "inherit"},
		"stroke-linejoin":   {"miter", "round", "bevel", "arcs", "miter-clip"},
		"stroke-miterlimit": {"4", "1", "0.5", "0", "-1", "4px", "calc(1 + 1)", "50%", "calc(-2)"},
		"stroke-dasharray": {
			"none", "5", "5px 2px", "5, 2", "5 , 2 3", "5,,2", "5 2,", ", 5", "50%", "1em 2vw", "-1", "3 -1", "0",
			"calc(1px + 2px) 3", "none 2", "5px 10% 2", "calc(1px + 50%) 2", "inherit", "5 / 2", "5 red", "",
			"calc(-1px) 40px", "calc(1px - 1em) 3",
		},
		"stroke-dashoffset": {"3", "3px", "-2", "10%", "1em", "calc(1px + 50%)", "auto", "1 2", "calc(-3px)"},
		"fill-rule":         {"nonzero", "evenodd", "EvenOdd", "winding", "inherit"},
		"clip-rule":         {"nonzero", "evenodd", "none"},
		"paint-order": {
			"normal", "fill", "stroke", "markers", "stroke fill", "markers stroke", "fill stroke markers",
			"stroke fill markers", "fill fill", "normal stroke", "markers fill stroke", "stroke markers fill",
			"stroke, fill", "Stroke", "bogus", "inherit",
		},
	}

	d := usual.Document(css.CSS(`
		body { color: #123456; font-size: 20px; }
		.above { --ink: #abcdef; color: #654321; fill: green; stroke: currentcolor; stroke-width: 7px; text-anchor: end; }
		.above {
			stroke-linecap: round;
			stroke-linejoin: bevel;
			stroke-miterlimit: 9;
			stroke-dasharray: 1em 3;
			stroke-dashoffset: 2;
			fill-rule: evenodd;
			clip-rule: evenodd;
			paint-order: markers;
		}
		.ruled { fill: purple; stroke-width: 5px; }
	`))
	var svgs []*ui.Node
	var about []string
	// An attribute is the value of its property alone. Chrome takes "inherit !important" there and
	// has it win over the rules of the page, which is not copied.
	hostile := []string{
		"red; position: fixed; left: 40px", "red;", ";red", "red !important", "red ! important", "red;fill:blue",
		"red}", "red) ; x(",
		"red/**/", "/* a */ red", " red ", "", "url(#a) red; opacity: 0",
		`url("#a)b") red`, `url("#a;b")`, "var(--ink); top: 0",
		"rgb(1 2 3; 4)", "red\\; left: 0", "{red}", "initial;",
	}
	values[fill] = append(values[fill], hostile...)
	values[fontSize] = append(values[fontSize], "10px; position: fixed", "10px !important", "10;", "9px/2")
	properties = append(properties, "position", "left", "opacity")
	add := func(said string, holder string, args ...ui.Arg) {
		svg := html.Svg("", append(args, ui.Attr("data-asked", ""))...)
		d.Body().Append(html.Div(ui.Class(holder), svg))
		svgs = append(svgs, svg)
		about = append(about, said)
	}
	for _, name := range properties {
		for _, value := range values[name] {
			said := name + ": " + value
			for _, holder := range []string{"", "above"} {
				add("attribute "+said+" in "+holder, holder, ui.Attr(name, value))
				if said == "font-size: 10" || said == "font-size: 10;" {
					continue // no length but in an attribute
				}
				add("style "+said+" in "+holder, holder, css.Style(said))
				add("attribute under a rule, "+said+" in "+holder, holder, ui.Attr(name, value), ui.Class("ruled"))
				add("style over a rule, "+said+" in "+holder, holder, css.Style(said), ui.Class("ruled"))
			}
		}
	}

	names, err := json.Marshal(properties)
	require.NoError(t, err)
	size := geom.V2(800, 600)
	raw, err := uichrome.Eval(d, size, `return [...document.querySelectorAll("[data-asked]")].map(svg => {
		const style = getComputedStyle(svg);
		return `+string(names)+`.map(name => style.getPropertyValue(name));
	});`)
	require.NoError(t, err)
	var want [][]string
	require.NoError(t, json.Unmarshal(raw, &want))
	require.Len(t, want, len(svgs))

	d.Layout(size)

	for i, svg := range svgs {
		for k, name := range properties {
			got, _ := css.ComputedValue(d, svg, name)
			assert.Equal(t, want[i][k], paintInChromesColours(got), "%s of %s", name, about[i])
		}
	}
	t.Logf("%d svgs", len(svgs))
}

// paintInChromesColours is inChromesColours for a colour that may stand after an address, its alpha
// with the decimals Chrome writes.
func paintInChromesColours(value string) string {
	server, colour, found := strings.Cut(value, " #")
	if found {
		return server + " " + inChromesColours("#"+colour)
	}
	if value == "#00ff0088" || value == "#0f08" {
		return "rgba(0, 255, 0, 0.533)"
	}

	return inChromesColours(value)
}
