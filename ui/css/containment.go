package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const (
	propContain   = "contain"
	kwStrict      = "strict"
	kwInlineSize  = "inline-size"
	kwLayout      = "layout"
	kwPaint       = "paint"
	containStyle  = "style"
	containSizeKw = "size"
)

// containWords are contain's containments in the order it is written in.
//
//nolint:gochecknoglobals // a fixed table
var containWords = []struct {
	word string
	set  computed.Containment
}{
	{containSizeKw, computed.ContainSize},
	{kwInlineSize, computed.ContainInlineSize},
	{kwLayout, computed.ContainLayout},
	{containStyle, computed.ContainStyle},
	{kwPaint, computed.ContainPaint},
}

const (
	containContent = computed.ContainLayout | computed.ContainStyle | computed.ContainPaint
	containStrict  = computed.ContainSize | containContent
)

// containmentOf is the set v names: none, strict or content alone, or
// each containment at most once, size and inline-size not both.
func containmentOf(v []Component) (computed.Containment, error) {
	v = items(v)
	bad := fmt.Errorf("contain takes none, strict, content, or size or inline-size, layout, style and paint, "+
		"found %q", join(v))
	if len(v) == 1 {
		switch {
		case isWord(v[0], kwNone):
			return 0, nil
		case isWord(v[0], kwStrict):
			return containStrict, nil
		case isWord(v[0], kwContent):
			return containContent, nil
		}
	}

	var set computed.Containment
	for _, c := range v {
		part, ok := containmentWord(c)
		if !ok || set&part != 0 {
			return 0, bad
		}
		set |= part
	}
	if set&computed.ContainSize != 0 && set&computed.ContainInlineSize != 0 {
		return 0, bad
	}
	return set, nil
}

func containmentWord(c Component) (computed.Containment, bool) {
	if c.Kind != Ident {
		return 0, false
	}
	for _, w := range containWords {
		if strings.EqualFold(c.Text, w.word) {
			return w.set, true
		}
	}
	return 0, false
}

func checkContain(v []Component) error {
	_, err := containmentOf(v)
	return err
}

// containText writes the set as contain is written: its containments in
// order, none for none; computed, strict and content stand for their
// sets.
func containText(set computed.Containment, computed bool) string {
	switch {
	case set == 0:
		return kwNone
	case computed && set == containStrict:
		return kwStrict
	case computed && set == containContent:
		return kwContent
	}

	var words []string
	for _, w := range containWords {
		if set&w.set != 0 {
			words = append(words, w.word)
		}
	}
	return strings.Join(words, " ")
}

// specifiedContain is a valid contain as Chrome writes it: strict and
// content as given, the rest in order.
func specifiedContain(v []Component) string {
	v = items(v)
	if len(v) == 1 && isWord(v[0], kwStrict, kwContent) {
		return strings.ToLower(v[0].Text)
	}
	set, err := containmentOf(v)
	if err != nil {
		return specifiedWords(v)
	}
	return containText(set, false)
}

func containProp() prop {
	set := func(_ *ctx, v []Component) computed.Containment {
		contained, _ := containmentOf(v)
		return contained
	}
	get := func(c *computed.Computed) *computed.Containment { return &c.Contain }
	return field(get, set, flips[computed.Containment]())
}

var _ = writes(propContain, func(s *computed.Computed) string { return containText(s.Contain, true) }, always)
