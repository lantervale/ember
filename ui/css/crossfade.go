package css

import (
	"fmt"
	"strings"
)

const fnCrossFade = "cross-fade"

// crossFadeTerm is cross-fade(): one or more pictures, each a url(), a
// gradient, another cross-fade() or a colour, with a percentage before
// or after it or none, separated by commas.
//
//nolint:gochecknoglobals // a grammar term, built once
var crossFadeTerm = term(func(c Component) error {
	if !isCrossFade(c) {
		return fmt.Errorf("expected cross-fade(), found %q", c.String())
	}
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if len(parts) == 0 || len(items(c.Args)) == 0 {
		return fmt.Errorf("cross-fade() needs a picture")
	}
	for _, part := range parts {
		_, share, err := fadePart(part)
		if err != nil {
			return err
		}
		if share != nil && outOfWhole(*share) {
			return fmt.Errorf("cross-fade(): %s is outside 0%% to 100%%", share.String())
		}
	}
	return nil
})

// outOfWhole reports a picture's percentage written plainly under 0% or
// over 100%, which cross-fade() refuses; a math function is held to the
// whole when it is resolved.
func outOfWhole(share Component) bool {
	if share.Kind != Percentage {
		return false
	}

	return share.Num < 0 || share.Num > 100
}

func isCrossFade(c Component) bool {
	return c.Kind == Function && strings.EqualFold(c.Text, fnCrossFade)
}

// fadePart splits one picture of a cross-fade() into the picture and its
// percentage, nil when none is written.
func fadePart(part []Component) (Component, *Component, error) {
	toks := items(part)
	var picture Component
	var share *Component
	found := false
	for i := range toks {
		t := toks[i]
		switch {
		case isShare(t) && share == nil:
			share = &toks[i]
		case !found && (urlTerm(t) == nil || gradientTerm(t) == nil || isCrossFade(t) || isImageFunction(t) ||
			colorTerm(t) == nil):
			picture, found = t, true
		default:
			return Component{}, nil, fmt.Errorf("cross-fade(): unexpected %q", t.String())
		}
	}
	if !found {
		return Component{}, nil, fmt.Errorf("cross-fade() needs a picture in each part")
	}
	return picture, share, nil
}

// isShare reports whether c is a cross-fade() picture's percentage: a
// percentage or a math function of one.
func isShare(c Component) bool {
	if c.Kind == Percentage {
		return true
	}
	if c.Kind != Function {
		return false
	}
	d, err := dimOf(c)
	return err == nil && d.Type() == typePercent
}

// fades reads cross-fade()'s pictures: each a picture by its address, a
// gradient or a colour, with its share of the whole, 0 to 1, held to the
// whole where its percentage is over or under it.
// shareOf is a cross-fade() picture's percentage c as a share of 1, a
// math function of it resolved on the element.
// fadeOf is the picture c of a cross-fade(): a gradient, a url() or a
// colour.
// canonicalCrossFade writes c, a cross-fade(), as getComputedStyle does:
// each picture as computed, then its percentage where one is written,
// held to 0-100.
// computedPicture writes one picture of a cross-fade() as computed.
// withCurrentColourWithin is c with current in place of currentcolor at
// any depth of its arguments.
