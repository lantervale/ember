package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnAttributeOfAnSvgSaysItsOwnPropertyAlone writes more than a value in the attributes that
// style an svg: a site may let them in where it keeps style out, so nothing else may come through.
func TestAnAttributeOfAnSvgSaysItsOwnPropertyAlone(t *testing.T) {
	attributes := []string{
		"fill", "stroke", "stroke-width", "fill-opacity", "stroke-opacity", "text-anchor",
		"font-size", "font-family", "font-weight", "font-style",
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset",
		"fill-rule", "clip-rule", "paint-order",
	}
	valid := []string{
		"red", "blue", "2px", "0.5", "0.5", "end", "30px", "serif", "bold", "italic",
		"round", "bevel", "9", "5 2", "3", "evenodd", "evenodd", "stroke",
	}

	for i, name := range attributes {
		for _, more := range []string{"; position: fixed", ";", " !important", "; " + name + ": inherit"} {
			d := usual.Document()
			plain, written := html.Svg(""), html.Svg("", ui.Attr(name, valid[i]+more))
			d.Body().Append(plain, written)

			d.Layout(geom.V2(200, 200))

			for _, asked := range []string{name, "position"} {
				want, _ := css.ComputedValue(d, plain, asked)
				got, _ := css.ComputedValue(d, written, asked)
				assert.Equal(t, want, got, "%s of %s=%q", asked, name, valid[i]+more)
			}
		}
	}
}
