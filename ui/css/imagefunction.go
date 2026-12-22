package css

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const fnImage = "image"

// imageFunctionTerm is image(): a direction tag, ltr or rtl, or none;
// then a picture by its address, a url() or a string, or none; then a
// colour after a comma, or none; one of the picture and the colour at
// least.
//
//nolint:gochecknoglobals // a grammar term, built once
var imageFunctionTerm = term(func(c Component) error {
	if !isImageFunction(c) {
		return fmt.Errorf("expected image(), found %q", c.String())
	}
	_, err := imageParts(c)
	return err
})

func isImageFunction(c Component) bool {
	return c.Kind == Function && strings.EqualFold(c.Text, fnImage)
}

// imageFunction is image() read: its tag, its picture's address as
// written and its colour, each where it is.
type imageFunction struct {
	tag     string
	src     *Component
	colour  *Component
	hasSrc  bool
	hasFill bool
}

// imageParts reads image()'s arguments.
func imageParts(c Component) (imageFunction, error) {
	var out imageFunction
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if len(parts) == 0 || len(parts) > 2 || len(items(c.Args)) == 0 {
		return out, fmt.Errorf("image() takes a picture, a colour or both")
	}
	first := items(parts[0])
	if len(first) > 0 && (isWord(first[0], "ltr") || isWord(first[0], "rtl")) {
		out.tag = strings.ToLower(first[0].Text)
		first = first[1:]
	}
	switch {
	case len(first) == 1 && (first[0].Kind == String || urlTerm(first[0]) == nil):
		out.src, out.hasSrc = &first[0], true
	case len(first) == 1 && len(parts) == 1 && colorTerm(first[0]) == nil:
		out.colour, out.hasFill = &first[0], true
		return out, nil
	case len(first) != 0:
		return out, fmt.Errorf("image(): expected a picture or a colour, found %q", join(first))
	}
	if len(parts) == 2 {
		second := items(parts[1])
		if len(second) != 1 || colorTerm(second[0]) != nil {
			return out, fmt.Errorf("image(): expected a colour after the comma, found %q", join(second))
		}
		out.colour, out.hasFill = &second[0], true
	}
	if !out.hasSrc && !out.hasFill {
		return out, fmt.Errorf("image() takes a picture, a colour or both")
	}
	return out, nil
}

// imageAddress is the address of image()'s picture: its string or its
// url(), resolved on the element.
func (x *ctx) imageAddress(fn imageFunction) string {
	if !fn.hasSrc {
		return ""
	}
	src := *fn.src
	if src.Kind == String {
		src = Component{Token: Token{Kind: URL, Text: src.Text}}
	}
	return imageSource(x, []Component{src})
}

// imageOf reads image() into img: its picture's address, its colour as
// the picture where it has none and as the fallback where it has one.
func (x *ctx) imageOf(c Component, img *computed.Image) {
	fn, err := imageParts(c)
	if err != nil {
		return
	}
	img.Source = x.imageAddress(fn)
	if !fn.hasFill {
		return
	}
	solid := computed.Solid(x.color(*fn.colour))
	if fn.hasSrc {
		img.Fallback = solid
		return
	}
	img.Gradient = solid
}

// imageFunctionSource is image() as an address for the places that keep
// one: its picture's, or, of a colour alone, the address of a cross-fade
// of that one colour, which composes a solid picture.
func (x *ctx) imageFunctionSource(c Component) string {
	fn, err := imageParts(c)
	if err != nil {
		return ""
	}
	if fn.hasSrc {
		return x.imageAddress(fn)
	}
	fade := computed.Fade{Color: x.color(*fn.colour), Colored: true}
	return FadeSource([]computed.Fade{fade})
}

// canonicalImageFunction writes image() as getComputedStyle does: its
// tag, its picture as url("…"), its colour as computed.
func (x *ctx) canonicalImageFunction(c Component) string {
	fn, err := imageParts(c)
	if err != nil {
		return x.written([]Component{c})
	}
	parts := make([]string, 0, 2)
	if fn.hasSrc {
		parts = append(parts, fn.tagged("url("+strconv.Quote(x.imageAddress(fn))+")"))
	}
	if fn.hasFill {
		current := currentColourOf(x.c)
		own := withCurrentColourWithin(*fn.colour, current)
		parts = append(parts, x.written(computedColours([]Component{own})))
	}
	return fnImage + "(" + strings.Join(parts, ", ") + ")"
}

// tagged is picture after the function's direction tag, where it has one.
func (fn imageFunction) tagged(picture string) string {
	if fn.tag == "" {
		return picture
	}
	return fn.tag + " " + picture
}

// specifiedImageFunction writes image() as the CSSOM serializes it
// specified: its tag, its picture as url("…"), its colour as written.
func specifiedImageFunction(c Component) (string, bool) {
	fn, err := imageParts(c)
	if err != nil {
		return "", false
	}
	parts := make([]string, 0, 2)
	if fn.hasSrc {
		src := fn.src.Text
		if fn.src.Kind == Function {
			src = items(fn.src.Args)[0].Text
		}
		parts = append(parts, fn.tagged("url("+strconv.Quote(src)+")"))
	}
	if fn.hasFill {
		parts = append(parts, specifiedFill(*fn.colour))
	}
	return fnImage + "(" + strings.Join(parts, ", ") + ")", true
}

// specifiedFill writes image()'s colour as the CSSOM serializes it: a
// relative colour as written, where Chrome keeps it unresolved inside an
// image, any other as a colour.
func specifiedFill(c Component) string {
	if c.Kind == Function && hasWord(c.Args, "from") {
		return strings.ToLower(c.Text) + "(" + specified(propBackgroundImage, c.Args) + ")"
	}
	return specifiedComponent(propBackgroundImage, c)
}
