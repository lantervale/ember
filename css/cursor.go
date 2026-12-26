package css

import (
	"fmt"
	"strings"
)

// cursorWords are the cursor keywords of CSS Basic User Interface.
//
//nolint:gochecknoglobals // lookup table
var cursorWords = strings.Fields("auto default none context-menu help pointer progress wait cell crosshair text " +
	"vertical-text alias copy move no-drop not-allowed grab grabbing e-resize n-resize ne-resize nw-resize s-resize " +
	"se-resize sw-resize w-resize ew-resize ns-resize nesw-resize nwse-resize col-resize row-resize all-scroll " +
	"zoom-in zoom-out")

// checkCursor validates cursor: images, each a url(), an image-set() of
// urls or a light-dark() of those, with a hot spot of two numbers or
// none, then one keyword, as CSS has it. ui draws none of the images: the
// keyword is the cursor it shows.
func checkCursor(v []Component) error {
	parts := splitOn(v, func(c Component) bool { return c.Kind == Comma })
	last := len(parts) - 1
	if len(parts[last]) != 1 || !isWord(parts[last][0], cursorWords...) {
		return fmt.Errorf("cursor ends with one of its keywords, found %q", join(parts[last]))
	}
	for _, part := range parts[:last] {
		if err := checkCursorImage(part); err != nil {
			return err
		}
	}
	return nil
}

// checkCursorImage validates one image of a cursor list: the image, then
// its hot spot, two numbers, or none.
func checkCursorImage(part []Component) error {
	if len(part) == 0 {
		return fmt.Errorf("empty item in cursor")
	}
	if err := cursorImageTerm(part[0]); err != nil {
		return err
	}
	spot := part[1:]
	if len(spot) == 0 {
		return nil
	}
	if len(spot) != 2 {
		return fmt.Errorf("a cursor's hot spot is two numbers, found %d values", len(spot))
	}
	hotSpot := dimTerm(allowNumber | noLength)
	for _, c := range spot {
		if err := hotSpot(c); err != nil {
			return err
		}
	}
	return nil
}

// cursorImageTerm accepts a cursor's image: a url(), an image-set() whose
// items are urls, or a light-dark() of those. A gradient is none.
func cursorImageTerm(c Component) error {
	switch {
	case urlTerm(c) == nil:
		return nil
	case c.Kind == Function && strings.EqualFold(c.Text, "image-set"):
		return checkCursorImageSet(c)
	case c.Kind == Function && strings.EqualFold(c.Text, "light-dark"):
		light, dark, ok := lightDark(c.Args)
		if !ok {
			return fmt.Errorf("light-dark() takes two values")
		}
		if err := cursorImageTerm(light); err != nil {
			return err
		}
		return cursorImageTerm(dark)
	}
	return fmt.Errorf("a cursor's image is a url() or an image-set(), found %q", c.String())
}

// checkCursorImageSet validates an image-set() of a cursor: each item a
// url() or a string, then its resolution or type(), or neither.
func checkCursorImageSet(c Component) error {
	for _, item := range splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma }) {
		if len(item) == 0 || len(item) > 3 {
			return fmt.Errorf("an image-set() item is an image and its resolution, found %q", join(item))
		}
		if item[0].Kind != String && urlTerm(item[0]) != nil {
			return fmt.Errorf("an image-set() of a cursor holds urls, found %q", item[0].String())
		}
		for _, option := range item[1:] {
			resolution := option.Kind == Dimension
			typed := option.Kind == Function && strings.EqualFold(option.Text, "type")
			if !resolution && !typed {
				return fmt.Errorf("an image-set() item's option is a resolution or a type(), found %q", option.String())
			}
		}
	}
	return nil
}
