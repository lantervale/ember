package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/values"
)

const (
	fnImageSet       = "image-set"
	fnWebkitImageSet = "-webkit-image-set"
	fnType           = "type"
)

// imageSetTerm is image-set(): one or more pictures separated by commas,
// each a string, a url(), a gradient, a cross-fade() or an image(), then its
// resolution and its type(), either of them or both, in any order. An
// image-set() holds no other.
//
//nolint:gochecknoglobals // a grammar term, built once
var imageSetTerm = term(func(c Component) error {
	if !isImageSet(c) {
		return fmt.Errorf("expected image-set(), found %q", c.String())
	}
	_, err := imageSetParts(c)

	return err
})

// isImageSet reports whether c is image-set(), or the prefixed name CSS has
// read as it.
func isImageSet(c Component) bool {
	return isFn(c, fnImageSet) || isFn(c, fnWebkitImageSet)
}

// imageSetPart is one picture of an image-set() as written: its resolution
// and its media type nil where it has none.
type imageSetPart struct {
	picture    Component
	resolution *Component
	media      *Component
}

// imageSetParts splits image-set() into its pictures.
func imageSetParts(c Component) ([]imageSetPart, error) {
	written := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	parts := make([]imageSetPart, 0, len(written))
	for _, one := range written {
		part, err := readImageSetPart(one)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("image-set() needs a picture")
	}

	return parts, nil
}

func readImageSetPart(written []Component) (imageSetPart, error) {
	if len(written) == 0 {
		return imageSetPart{}, fmt.Errorf("image-set() needs a picture in each part")
	}

	part := imageSetPart{picture: written[0]}
	if part.picture.Kind != String {
		if err := setPictureTerm(part.picture); err != nil {
			return imageSetPart{}, fmt.Errorf("image-set(): %w", err)
		}
	}
	for i := range written[1:] {
		option := &written[1+i]
		switch {
		case isFn(*option, fnType) && part.media == nil:
			media, err := mediaTypeOf(*option)
			if err != nil {
				return imageSetPart{}, err
			}
			part.media = &media
		case part.resolution == nil && checkResolution(*option) == nil:
			part.resolution = option
		default:
			return imageSetPart{}, fmt.Errorf(
				"image-set(): expected a resolution or a type() after a picture, found %q", option.String())
		}
	}

	return part, nil
}

// setPictureTerm is a picture of an image-set() that is not a string.
//
//nolint:gochecknoglobals // a grammar term, built once
var setPictureTerm = either(urlTerm, gradientTerm, crossFadeTerm, imageFunctionTerm)

// mediaTypeOf is the one string type() holds.
func mediaTypeOf(c Component) (Component, error) {
	args := items(c.Args)
	if len(args) != 1 || args[0].Kind != String {
		return Component{}, fmt.Errorf("type() takes a media type in quotes, found %q", c.String())
	}

	return args[0], nil
}

// checkResolution checks a resolution, which is refused under 0 unless a
// math function makes it.
func checkResolution(c Component) error {
	if c.Kind != Dimension && c.Kind != Function {
		return fmt.Errorf("expected a resolution, found %q", c.String())
	}
	d, err := dimOf(c)
	if err != nil {
		return err
	}
	if d.Type() != typeResolution {
		return fmt.Errorf("expected a resolution, found %s", d.Type())
	}
	if c.Kind == Dimension && c.Num < 0 {
		return fmt.Errorf("a resolution is 0 or more, found %q", c.String())
	}

	return nil
}

// readImageSet reads image-set()'s pictures, each at 1x where it says no
// resolution; nil where its arguments are not image-set()'s.
func readImageSet(c Component) []values.ImageChoice {
	parts, err := imageSetParts(c)
	if err != nil {
		return nil
	}

	choices := make([]values.ImageChoice, len(parts))
	for i, part := range parts {
		choices[i] = readImageChoice(part)
	}

	return choices
}

func readImageChoice(part imageSetPart) values.ImageChoice {
	choice := values.ImageChoice{Resolution: values.Resolutions(1)}
	if part.picture.Kind == String {
		choice.Picture = values.Image{
			Kind:    values.ImageAddress,
			Address: part.picture.Text,
		}
	} else {
		choice.Picture, _ = readImageAsWritten([]Component{part.picture})
	}
	if part.resolution != nil {
		choice.Resolution, _ = dimOf(*part.resolution)
	}
	if part.media != nil {
		choice.Typed = true
		choice.Type = part.media.Text
	}

	return choice
}

// specifiedImageSet writes image-set() as the CSSOM serializes it specified,
// by its standard name: each picture, a string as the url() it stands for,
// its resolution, 1x where none is written, then its type(). One that waits for the
// element, for sibling-index() in a resolution, keeps its arguments as written.
func specifiedImageSet(name string, c Component) string {
	parts, err := imageSetParts(c)
	if err != nil {
		return fnImageSet + "(" + specifiedText(name, c.Args) + ")"
	}

	texts := make([]string, len(parts))
	for i, part := range parts {
		picture := specifiedComponent(name, part.picture)
		if part.picture.Kind == String {
			picture = fnURL + "(" + cssQuoted(part.picture.Text) + ")"
		}
		resolution := "1x"
		if part.resolution != nil {
			resolution = specifiedComponent(name, *part.resolution)
		}
		texts[i] = picture + " " + resolution
		if part.media != nil {
			texts[i] += " " + mediaTypeText(part.media.Text)
		}
	}

	return fnImageSet + "(" + strings.Join(texts, ", ") + ")"
}
