package css

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// Declaration is one property and its value, as the engine applies it
// (decision 0299). The value as it was written is the language's: sourceOf.
type Declaration = rules.Declaration

// source is what the language keeps of a declaration's value.
type source struct {
	// text is the value as it stands in the text it was read from, "" for one kept in
	// tokens. It is split again when a script or the inspector asks (value): the tokens
	// of a value weigh far more than it, and no style is computed from them.
	text string
	// tokens is the value of a custom property and of what each element settles (late),
	// which the cascade reads for elements, and any whose text says something else.
	tokens []Component
	late   bool
	// computed is a custom property's value as the computed value css
	// keeps, its text, once an element took it as it is written
	// (customValue).
	computed    any
	hasComputed bool
}

// value is the value in tokens, without surrounding whitespace and !important.
func (s *source) value() []Component {
	if s.text != "" {
		return componentsOf(s.text)
	}

	return s.tokens
}

// substituted reports whether the value holds a function each element replaces.
func (s *source) substituted() bool { return s.late && hasVar(s.tokens) }

// unwritten is the source of a declaration the language did not write.
var unwritten = &source{} //nolint:gochecknoglobals // never written to

// sources hands out what the language keeps of a sheet's declarations by the
// chunk: one allocation for a chunk of them instead of one each (#1276). A
// chunk outlives the sheet by the pointers its declarations keep, as the single
// sources did. The first chunk is one source and each next one twice as large, up
// to sourceChunk, so a style attribute of one declaration costs what it did and a
// sheet of hundreds costs a few allocations.
type sources struct {
	free []source
	size int
}

const (
	// sourceFirst is how many declarations the first allocation of sources serves.
	sourceFirst = 1
	// sourceChunk is how many the largest serves.
	sourceChunk = 64
)

// next is one blank source.
func (s *sources) next() *source {
	if len(s.free) == 0 {
		s.size = min(max(s.size*2, sourceFirst), sourceChunk)
		s.free = make([]source, s.size)
	}
	kept := &s.free[0]
	s.free = s.free[1:]

	return kept
}

// sourceOf is what d keeps of its text.
func sourceOf(d *Declaration) *source {
	kept, ours := d.Source().(*source)
	if !ours {
		return unwritten
	}

	return kept
}

// declarationText is d without its semicolon: as it was written, or from its
// value for one written in Go, a comment naming the property where that value
// has no text.
func declarationText(d *Declaration) string {
	text, err := declarationWritten(d)
	if err != nil {
		return "/* " + err.Error() + " */"
	}

	return text
}

// declarationWritten is declarationText, with an error for a declaration written
// in Go whose value has no text.
func declarationWritten(d *Declaration) (string, error) {
	value := declaredValue(d)
	if value == "" && d.Source() == nil {
		return "", fmt.Errorf("css: the value of %s has no text", d.WrittenName())
	}

	text := d.WrittenName() + ": " + value
	if d.Important() {
		text += " !important"
	}

	return text, nil
}

// declaredValue is the value of d as it was written, or from what it is for one
// written in Go, "" where that has no text.
func declaredValue(d *Declaration) string {
	if d.Source() == nil {
		return typedValueText(d)
	}

	return join(sourceOf(d).value())
}

// typedValueText is the value of d from what it is, not from its tokens; "" for
// one with no text.
func typedValueText(d *Declaration) string {
	if d.Keyword() != rules.NoKeyword {
		return d.Keyword().String()
	}

	if named := d.Variables(); d.Late() != nil && len(named) == 1 {
		return overVariable(d, named[0])
	}

	specified, read := d.Specified()
	if !read {
		return ""
	}
	if given := givenInGo(d); given != nil {
		return settledText(given)
	}

	return specifiedInGo(d.Name(), specified)
}

// writtenValue is the value of d as tokens: as it was written, or those of its
// text for one written in Go, none where that has no text.
func writtenValue(d *Declaration) []Component {
	if d.Source() != nil {
		return sourceOf(d).value()
	}

	return componentsOf(typedValueText(d))
}

// specifiedInGo is specified, a value of the longhand name, as CSS; "" for one
// with no text.
func specifiedInGo(name string, specified any) string {
	write := languageProps[name].write
	if write == nil {
		return ""
	}

	text := write(specified)
	if text == "" || !accepts(name, text) {
		return ""
	}

	return text
}

// accepts reports whether the grammar of the longhand name takes text.
func accepts(name, text string) bool {
	check, known := checks[name]

	return !known || check(items(componentsOf(text))) == nil
}

// keywordOf is the keyword of the cascade v is alone.
func keywordOf(v []Component) rules.Keyword {
	word, alone := soleWord(v)
	if !alone || word.Kind != Ident {
		return rules.NoKeyword
	}

	return rules.KeywordNamed(strings.ToLower(word.Text))
}

// soleWord is the one component of v that is not whitespace, when there
// is exactly one.
func soleWord(v []Component) (Component, bool) {
	var word Component
	found := false
	for _, c := range v {
		if c.Kind == Whitespace {
			continue
		}
		if found {
			return Component{}, false
		}
		word, found = c, true
	}
	return word, found
}

// namesInherit reports whether v names inherit: alone, beside a var() that may leave it
// alone once substituted, or as what a var() falls back to.
func namesInherit(v []Component) bool {
	return slices.ContainsFunc(v, func(c Component) bool {
		return isWord(c, kwInherit) || namesInherit(c.Args)
	})
}

// draft is a declaration while it is read: its name and its value change as
// what a vendor wrote, and what a logical property stands for, are read.
type draft struct {
	name    string
	logical string
	flow    bool

	value []Component
	// text is value as it was written, "" where it reads as something else.
	text      string
	important bool
	pos       Pos
	// scripted is set for a declaration a script's typed OM made (Scripted).
	scripted bool
}

// withoutImportant is value without the !important it may end with, and whether
// it did.
func withoutImportant(value []Component) ([]Component, bool) {
	last := len(value) - 1
	if last < 1 || !isWord(value[last], "important") {
		return value, false
	}

	bang := last - 1
	for bang >= 0 && value[bang].Kind == Whitespace {
		bang--
	}
	if bang < 0 || value[bang].Kind != Delim || value[bang].Text != "!" {
		return value, false
	}

	return trim(value[:bang]), true
}

// standPhysically names a logical property by the physical one it is in
// horizontal left-to-right lines, and keeps the name it was written with.
func (d *draft) standPhysically() {
	physical, isLogical := properties.Logical[d.name]
	if isLogical {
		d.logical, d.name = d.name, physical
	}

	d.flow = isLogical || properties.FlowShorthands[d.name]
}

// declaration is d as the cascade reads it, of a sheet at origin: a shorthand's
// value by longhand, a described longhand's as read; late, one the element
// settles, is kept as it was written.
func (d *draft) declaration(origin *rules.Origin, late bool, kept *source) Declaration {
	parts := rules.Parts{
		Name:       d.name,
		Logical:    d.logical,
		Flow:       d.flow,
		Important:  d.important,
		Pos:        d.pos,
		Origin:     origin,
		Keyword:    keywordOf(d.value),
		MayInherit: namesInherit(d.value),
	}

	kept.late = late
	if late {
		d.value = slices.Clone(d.value) // of its own, not the end of all the declaration's
	}
	if late || d.text == "" {
		kept.tokens = d.value
	} else {
		kept.text = d.text
	}

	_, shorthand := properties.Shorthands[d.name]
	switch {
	case late:
		parts.Late = d.lateOnce()
	case shorthand:
		longhands, _ := expand(d.name, items(d.value))
		parts.Longhands = readLonghands(longhands)
	default:
		parts.Specified, parts.Read = readLonghand(d.name, items(d.value))
		if d.scripted {
			parts.Specified = scriptedValue(parts.Specified)
		}
	}
	parts.Source = kept

	return rules.NewDeclaration(parts)
}

// scriptedValue is specified as a script's typed OM set it: a corner's radii marked
// so, which the engine keeps below zero as Chrome does; any other value as it is,
// held to its range as a calculation is.
func scriptedValue(specified any) any {
	corner, isCorner := specified.(values.Corner)
	if !isCorner {
		return specified
	}
	corner[0] = corner[0].Scripted()
	corner[1] = corner[1].Scripted()

	return corner
}

// lateOnce is the late value of the longhand or the shorthand d names; nil for a
// custom property, and for a name that has no reader.
func (d *draft) lateOnce() any {
	if _, shorthand := properties.Shorthands[d.name]; shorthand {
		return lateShorthand(d.name, d.writtenName(), d.value)
	}

	entry, described := languageProps[d.name]
	if !described || entry.late == nil {
		return nil
	}

	return entry.late(d.name, d.writtenName(), d.value)
}

// writtenName is the property's name as written, a logical one's too.
func (d *draft) writtenName() string {
	if d.logical != "" {
		return d.logical
	}

	return d.name
}

// readLonghands is what each longhand of a shorthand reads of its share of the
// value, those left out whose share is a keyword of the cascade or reads as
// nothing.
func readLonghands(written map[string][]Component) map[string]any {
	specified := make(map[string]any, len(written))
	for name, share := range written {
		value, read := readShare(name, share)
		if read {
			specified[name] = value
		}
	}

	return specified
}

// initialsRead are the initial values as their longhands read them, once for
// every shorthand that leaves one out.
//
//nolint:gochecknoglobals // derived from the properties, built once and shared
var initialsRead = sync.OnceValue(func() map[string]any {
	read := make(map[string]any, len(initials))
	for name, initial := range initials {
		value, reads := readLonghand(name, initial)
		if reads {
			read[name] = value
		}
	}

	return read
})

// readShare is what the longhand name reads of its share of a shorthand's
// value.
func readShare(name string, share []Component) (any, bool) {
	initial := initialValue(name)
	leftOut := len(share) > 0 && len(share) == len(initial) && &share[0] == &initial[0]
	if leftOut {
		value, read := initialsRead()[name]
		return value, read
	}

	return readLonghand(name, items(share))
}

// readLonghand is what the longhand name reads of vals, given without
// whitespace; false for a keyword of the cascade and for no value.
func readLonghand(name string, vals []Component) (any, bool) {
	entry, described := languageProps[name]
	if !described || entry.read == nil {
		return nil, false
	}
	if len(vals) == 0 || globalKeyword(vals) != "" {
		return nil, false
	}

	return entry.read(vals)
}
