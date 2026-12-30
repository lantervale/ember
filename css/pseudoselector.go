package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

// partStatesOf is cs without the pseudo-classes that follow a scrollbar's
// or a control's part, and the states they ask for; cs as it is when it
// ends with none.
func partStatesOf(cs []Component) ([]Component, selectors.PartState) {
	var want selectors.PartState
	n := len(cs)
	for n >= 3 && cs[n-2].Kind == Colon && cs[n-3].Kind != Colon && cs[n-1].Kind == Ident {
		st, ok := selectors.PartStateNamed(strings.ToLower(cs[n-1].Text))
		if !ok {
			break
		}
		want |= st
		n -= 2
	}
	if want == 0 || n < 3 || cs[n-2].Kind != Colon || cs[n-3].Kind != Colon || cs[n-1].Kind != Ident {
		return cs, 0
	}
	if name := strings.ToLower(cs[n-1].Text); !scrollbarPart(name) &&
		(!controlPart(name) || want&^(selectors.PartHover|selectors.PartActive) != 0) {
		return cs, 0
	}
	return cs[:n], want
}

// partElements are the pseudo-elements a ::part() may have.
//
//nolint:gochecknoglobals // lookup table
var partElements = strings.Fields("before after placeholder first-line first-letter file-selector-button marker " +
	"selection backdrop highlight spelling-error grammar-error target-text search-text")

// partTailOf is cs without what follows its ::part(), and that as
// written: the pseudo-classes a part may have, those of user action and
// state but none that reads the tree, then one pseudo-element it may
// have. cs is as it is, and "", when it holds no ::part() or anything
// else follows it, which parseComplex refuses.
func partTailOf(cs []Component) ([]Component, string) {
	at := slices.IndexFunc(cs, func(c Component) bool { return c.Kind == Function && strings.EqualFold(c.Text, "part") })
	if at < 2 || cs[at-1].Kind != Colon || cs[at-2].Kind != Colon || at == len(cs)-1 {
		return cs, ""
	}
	tail := cs[at+1:]
	i := 0
	for i < len(tail) {
		if i+1 >= len(tail) || tail[i].Kind != Colon {
			return cs, ""
		}
		if tail[i+1].Kind == Colon {
			last := i+3 == len(tail)
			named := strings.EqualFold(tail[i+2].Text, "highlight")
			element := tail[i+2].Kind == Ident && !named || tail[i+2].Kind == Function && named
			if !last || !element || !slices.Contains(partElements, asciiLower(tail[i+2].Text)) {
				return cs, ""
			}
			break
		}
		if !partClass(tail[i+1]) {
			return cs, ""
		}
		i += 2
	}
	return cs[:at+1], selectorText(tail)
}

// partClass reports whether a ::part() may have the pseudo-class t names:
// one ui reads that does not read the tree.
func partClass(t Component) bool {
	read := undeclared().pseudoClass
	if t.Kind == Function {
		read = undeclared().pseudoFunction
	} else if t.Kind != Ident {
		return false
	}
	p, _, err := read(t)
	if err != nil {
		return false
	}

	// A part has no host and no slot of its own: Chrome refuses them.
	ofShadowTrees := p.Kind() == selectors.KindShadow

	return !p.ReadsTree() && !ofShadowTrees
}

// nativeOf is cs without its :-ember-native, and whether it had one.
func nativeOf(cs []Component) ([]Component, bool) {
	return withoutClass(cs, selectors.NativeClass)
}

// plainOf is cs without its :-ember-plain, and whether it had one.
func plainOf(cs []Component) ([]Component, bool) {
	return withoutClass(cs, selectors.PlainClass)
}

// baseSelectOf is cs without its :-ember-base-select, and whether it had one.
func baseSelectOf(cs []Component) ([]Component, bool) {
	return withoutClass(cs, selectors.BaseSelectClass)
}

// withoutClass is cs without its pseudo-class name, and whether it had it.
func withoutClass(cs []Component, name string) ([]Component, bool) {
	for i := 1; i < len(cs); i++ {
		named := cs[i].Kind == Ident && strings.EqualFold(cs[i].Text, name)
		single := cs[i-1].Kind == Colon && (i < 2 || cs[i-2].Kind != Colon)
		if named && single {
			kept := append(slices.Clip(cs[:i-1]), cs[i+1:]...)
			return kept, true
		}
	}
	return cs, false
}

// windowInactive is cs without the :window-inactive that follows its
// ::selection, and whether it had one: the one pseudo-class Chrome takes
// after a pseudo-element that ui has.
func windowInactive(cs []Component) ([]Component, bool) {
	n := len(cs)
	if n < 4 || cs[n-2].Kind != Colon || cs[n-3].Kind == Colon || !isWord(cs[n-1], "window-inactive") {
		return cs, false
	}
	if name, k, err := pseudoElementAt(cs[:n-2]); err != nil || k == 0 || name != kwSelection {
		return cs, false
	}
	return cs[:n-2], true
}

// pseudoElementAt reads the pseudo-element a complex selector ends with:
// its name and how many components it takes, 0 when it ends with none.
func pseudoElementAt(cs []Component) (string, int, *SelectorError) {
	n := len(cs)
	if n < 2 || cs[n-2].Kind != Colon || cs[n-1].Kind != Ident && cs[n-1].Kind != Function {
		return "", 0, nil
	}
	last := cs[n-1]
	name := strings.ToLower(last.Text)
	pe, known := properties.PseudoElements[name]
	two := n >= 3 && cs[n-3].Kind == Colon
	if !two && (!known || !pe.Legacy || last.Kind != Ident) {
		return "", 0, nil
	}
	colons := 2
	if two {
		colons = 3
	}
	switch {
	case !known && strings.HasPrefix(name, "-"):
		return "", 0, selErr(last, "the vendor-prefixed pseudo-element ::%s is not supported", name)
	case !known:
		return "", 0, selErr(last, "unknown pseudo-element ::%s", name)
	case pe.Status == properties.PseudoRefused:
		return "", 0, selErr(last, "%s", pe.Why)
	case last.Kind == Function && pe.Form == properties.FormName:
		return "", 0, selErr(last, "::%s takes no ( )", name)
	case last.Kind == Ident && pe.Form == properties.FormFunction:
		return "", 0, selErr(last, "::%s takes an argument in ( )", name)
	case last.Kind == Function && len(trim(last.Args)) == 0:
		return "", 0, selErr(last, "::%s() is empty", name)
	}
	if name == kwMarker && colons == 3 && n >= 6 && cs[n-4].Kind == Ident && cs[n-5].Kind == Colon &&
		cs[n-6].Kind == Colon && isWord(cs[n-4], "before", "after") {
		return strings.ToLower(cs[n-4].Text) + "::marker", 6, nil
	}
	return name, colons, nil
}

// scrollbarPart reports whether name is a part of a scrollbar, which
// takes the pseudo-classes of partStates.
func scrollbarPart(name string) bool {
	return strings.HasPrefix(name, selectors.Scrollbar) || name == selectors.Resizer
}

// controlPart reports whether name is a part of a range, a progress or a
// meter, which takes :hover and :active.
func controlPart(name string) bool {
	switch name {
	case selectors.ProgressInner, selectors.ProgressBar, selectors.ProgressValue,
		selectors.SliderContainer, selectors.SliderTrack, selectors.SliderThumb,
		selectors.MeterInner, selectors.MeterBar,
		selectors.MeterOptimum, selectors.MeterSuboptimum, selectors.MeterEvenLessGood:
		return true
	}
	return false
}
