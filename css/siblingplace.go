package css

import "slices"

// isSiblingPlace reports whether c is sibling-index() or sibling-count(), which take
// nothing.
func isSiblingPlace(c Component) bool {
	isPlace := isFn(c, fnSiblingIndex) || isFn(c, fnSiblingCount)

	return c.Kind == Function && isPlace && len(trim(c.Args)) == 0
}

// hasSiblingPlace reports whether v names sibling-index() or sibling-count(), with
// arguments or without, at any depth.
func hasSiblingPlace(v []Component) bool {
	return slices.ContainsFunc(v, func(c Component) bool {
		isPlace := isFn(c, fnSiblingIndex) || isFn(c, fnSiblingCount)

		return c.Kind == Function && isPlace || hasSiblingPlace(c.Args)
	})
}

// firstSibling is v as an only child has it: each sibling-index() and sibling-count()
// is 1.
func firstSibling(v []Component) []Component {
	placed := slices.Clone(v)
	for i, c := range placed {
		if isSiblingPlace(c) {
			placed[i] = Component{Token: Token{Kind: Number, Num: 1, Int: true, Text: "1"}}
			continue
		}
		if len(c.Args) > 0 {
			placed[i].Args = firstSibling(c.Args)
		}
	}

	return placed
}

// onlyPlaced reports whether the functions the cascade replaces in v are all of the
// element's own place: random(), sibling-index() and sibling-count(). The page says
// nothing of them, so v is read where it is declared.
func onlyPlaced(v []Component) bool {
	for _, c := range v {
		if c.Kind != Function {
			continue
		}
		isPlaced := isFn(c, fnRandom) || isFn(c, fnSiblingIndex) || isFn(c, fnSiblingCount)
		if substitutes(c) && !isPlaced || !onlyPlaced(c.Args) {
			return false
		}
	}

	return true
}
