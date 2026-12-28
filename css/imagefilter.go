package css

import (
	"fmt"
	"slices"

	"github.com/lantervale/ember/internal/values"
)

const fnFilter = "filter"

// backgroundImageTerm is an image of a background: any image, or a
// filter(), which goes nowhere else.
//
//nolint:gochecknoglobals // a grammar term, built once
var backgroundImageTerm = either(imageTerm, filterImageTerm)

// filterImageTerm is filter(): a picture, an image or its address in
// quotes, then after a comma the filter functions it is shown through.
//
//nolint:gochecknoglobals // a grammar term, built once
var filterImageTerm = term(func(c Component) error {
	if !isFilterImage(c) {
		return fmt.Errorf("expected filter(), found %q", c.String())
	}
	_, _, err := filterImageParts(c)

	return err
})

func isFilterImage(c Component) bool {
	return c.Kind == Function && isFn(c, fnFilter)
}

// filterImageParts splits filter() into its picture and its filter
// functions.
func filterImageParts(c Component) (Component, []Component, error) {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if len(parts) != 2 || len(parts[0]) != 1 || len(parts[1]) == 0 {
		return Component{}, nil, fmt.Errorf("filter() takes a picture, a comma and filter functions")
	}

	picture, filters := parts[0][0], parts[1]
	if picture.Kind != String {
		if err := imageTerm(picture); err != nil {
			return Component{}, nil, fmt.Errorf("filter(): %w", err)
		}
	}
	for _, f := range filters {
		if _, ok := filterURL(f); ok || f.Kind != Function {
			return Component{}, nil, fmt.Errorf("filter(): expected a filter function, found %q", f.String())
		}
	}
	if err := checkFilter(filters); err != nil {
		return Component{}, nil, fmt.Errorf("filter(): %w", err)
	}

	return picture, filters, nil
}

// readFilterImage reads filter(): its picture and its filters; nil where
// its arguments are not filter()'s.
func readFilterImage(c Component) *values.FilteredImage {
	picture, functions, err := filterImageParts(c)
	if err != nil {
		return nil
	}

	filtered := &values.FilteredImage{}
	if picture.Kind == String {
		filtered.Picture.Kind = values.ImageAddress
		filtered.Picture.Address = addressOf(picture)
	} else {
		filtered.Picture, _ = readImageAsWritten([]Component{picture})
	}
	filtered.Filters, _ = readFilters(functions)

	return filtered
}

// specifiedFilterImage writes filter() as the CSSOM serializes it
// specified: an address in quotes as a url().
func specifiedFilterImage(name string, c Component) string {
	args := slices.Clone(c.Args)
	for i := range args {
		if args[i].Kind == String {
			args[i].Kind = URL
		}
	}

	return fnFilter + "(" + specified(name, args) + ")"
}
