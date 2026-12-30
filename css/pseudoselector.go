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

// The pseudo-elements that something may follow, all of which match nothing: pseudo-classes,
// then another pseudo-element, a button having none and what a slot shows no pseudo-class.
const (
	partElement    = "part"
	slottedElement = "slotted"
	fileButton     = "file-selector-button"
	detailsContent = "details-content"
)

// afterSlotted are the pseudo-elements that ::slotted() may have.
//
//nolint:gochecknoglobals // lookup table
var afterSlotted = strings.Fields("before after marker placeholder backdrop file-selector-button details-content " +
	"view-transition view-transition-group view-transition-image-pair view-transition-old view-transition-new " +
	"view-transition-group-children scroll-marker scroll-marker-group scroll-button checkmark picker picker-icon " +
	"permission-icon")

// tailOf is cs without what follows its ::part(), ::slotted(), ::file-selector-button or
// ::details-content, and that as CSSOM writes it. cs is as it is, and "", when it holds none of them, or when
// something follows that may not, which parseComplex refuses.
func tailOf(cs []Component) ([]Component, string) {
	for i := 2; i < len(cs)-1; i++ {
		name, tailed := tailedElement(cs[i])
		if !tailed || cs[i-1].Kind != Colon || cs[i-2].Kind != Colon {
			continue
		}
		tail := withBothColons(cs[i+1:])
		if !mayFollow(name, tail) {
			return cs, ""
		}

		return cs[:i+1], tailText(tail)
	}

	return cs, ""
}

// withBothColons is tail with two colons before a pseudo-element that may be written with one, as
// :before.
func withBothColons(tail []Component) []Component {
	var out []Component
	for i, c := range tail {
		single := i > 0 && tail[i-1].Kind == Colon && (i < 2 || tail[i-2].Kind != Colon)
		if single && c.Kind == Ident && properties.PseudoElements[asciiLower(c.Text)].Legacy {
			out = append(out, tail[i-1])
		}
		out = append(out, c)
	}

	return out
}

// tailText is tail as CSSOM writes it, the names in lower case.
func tailText(tail []Component) string {
	written := slices.Clone(tail)
	for i := range written {
		written[i].Text = asciiLower(written[i].Text)
	}

	return selectorText(written)
}

// tailedElement is the name of the pseudo-element t names, and whether something may follow it.
func tailedElement(t Component) (string, bool) {
	name := asciiLower(t.Text)
	if name == partElement || name == slottedElement {
		return name, t.Kind == Function
	}

	return name, t.Kind == Ident && (name == fileButton || name == detailsContent)
}

// mayFollow reports whether tail may stand after the pseudo-element name: the pseudo-classes it
// takes, then one pseudo-element, with what may follow that.
func mayFollow(name string, tail []Component) bool {
	for len(tail) > 0 {
		if len(tail) < 2 || tail[0].Kind != Colon {
			return false
		}
		if tail[1].Kind == Colon {
			return elementMayFollow(name, tail)
		}
		if !classMayFollow(name, tail[1]) {
			return false
		}
		tail = tail[2:]
	}

	return true
}

// elementMayFollow reports whether tail, two colons and a name first, is a pseudo-element that may
// stand after the pseudo-element name, and what may follow that.
func elementMayFollow(name string, tail []Component) bool {
	if len(tail) < 3 || name == fileButton {
		return false
	}
	next, tailed := tailedElement(tail[2])
	if next == partElement || next == slottedElement {
		return false
	}
	if name == slottedElement && !slices.Contains(afterSlotted, next) {
		return false
	}
	if tailed {
		return mayFollow(next, tail[3:])
	}

	_, taken, err := pseudoElementAt(tail)

	return err == nil && taken == len(tail)
}

// classMayFollow reports whether the pseudo-element name may have the pseudo-class t names: none
// that reads the tree, and for a file field's button those of what the user does alone. A :not()
// may hold only such, and what is wrong in an :is() or a :where() is forgiven.
func classMayFollow(name string, t Component) bool {
	if name == slottedElement {
		return false
	}
	if t.Kind == Function {
		switch asciiLower(t.Text) {
		case notClass:
			return holdsOnlyClasses(name, t.Args)
		case isClass, whereClass:
			return partClass(t)
		}
	}
	if name == fileButton {
		return t.Kind == Ident && isWord(t, "hover", "active", "focus", "focus-visible", "focus-within")
	}

	return partClass(t)
}

// holdsOnlyClasses reports whether args are selectors made of pseudo-classes that the
// pseudo-element name may have.
func holdsOnlyClasses(name string, args []Component) bool {
	for _, one := range splitOn(args, func(c Component) bool { return c.Kind == Comma }) {
		one = trim(one)
		if len(one) == 0 {
			return false
		}
		for len(one) > 0 {
			if len(one) < 2 || one[0].Kind != Colon || one[1].Kind == Colon || !classMayFollow(name, one[1]) {
				return false
			}
			one = one[2:]
		}
	}

	return true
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

	// A part has no host and no slot of its own, is no heading and no caption: Chrome refuses them.
	refused := p.Kind() == selectors.KindShadow || p.Kind() == selectors.KindHeading || isWord(t, "current")

	return !p.ReadsTree() && !refused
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
