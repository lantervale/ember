package export

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// Chrome gives an element of no HTML tag no text to edit, no list to choose from and no
// modal, so one that ui gave a behaviour is written under the tag that has it: its stand-in.
// It wears nothing of that tag's look, and a rule on its own name still matches it.

// nameMark is the attribute that holds the name of an element written under another.
const nameMark = "data-ember-name"

// behaviourTags are the tags that do in Chrome what each behaviour does. A press needs
// none: a tab index is enough for it.
//
//nolint:gochecknoglobals,exhaustive // lookup table; a press and no behaviour need no tag
var behaviourTags = map[dom.Behaviour]dom.Tag{
	dom.Check:         dom.Input,
	dom.Range:         dom.Input,
	dom.EditLine:      dom.Input,
	dom.EditText:      dom.Textarea,
	dom.Labels:        dom.Label,
	dom.OpensModal:    dom.Dialog,
	dom.Choice:        dom.Select,
	dom.Offered:       dom.Option,
	dom.Disclosure:    dom.Details,
	dom.Discloser:     dom.Summary,
	dom.ShowsProgress: dom.Progress,
	dom.ShowsPicture:  dom.Img,
}

// partTags are the tags of a table's parts, which alone take a colspan.
//
//nolint:gochecknoglobals,exhaustive // lookup table; a column holds nothing to write
var partTags = map[computed.TablePart]dom.Tag{
	computed.TableHeaderGroup: dom.Thead,
	computed.TableRowGroup:    dom.Tbody,
	computed.TableFooterGroup: dom.Tfoot,
	computed.TableRow:         dom.Tr,
	computed.TableCell:        dom.Td,
	computed.TableCaption:     dom.Caption,
}

// writtenAs is the tag n is written under: its own unless it has none of HTML's and does
// what one of them does.
func writtenAs(n *dom.Node) dom.Tag {
	if dom.TagOf(n) != dom.Unknown {
		return dom.TagOf(n)
	}
	if tag, ok := behaviourTags[dom.BehaviourOf(n)]; ok {
		return tag
	}

	return tableTag(n)
}

// tableTag is the tag of the part of a table n is shown as, in a table a parser keeps
// whole.
func tableTag(n *dom.Node) dom.Tag {
	table := n
	for table != nil && partTag(table) != dom.Table {
		table = dom.ParentOf(table)
	}
	if table == nil || !wellFormed(table) {
		return dom.Unknown
	}

	return partTag(n)
}

// partTag is the tag n has or, with none of HTML's, that of what it is in a table by its
// display.
func partTag(n *dom.Node) dom.Tag {
	st := dom.Data(n).Style
	if dom.TagOf(n) != dom.Unknown || st == nil {
		return dom.TagOf(n)
	}
	if st.Table {
		return dom.Table
	}
	if tag, ok := partTags[st.TablePart]; ok {
		return tag
	}

	return dom.Unknown
}

// wellFormed reports whether every part of table stands where a parser wants it, which
// moves out of the table what does not.
func wellFormed(table *dom.Node) bool {
	groups := []dom.Tag{dom.Thead, dom.Tbody, dom.Tfoot}
	inside := map[dom.Tag][]dom.Tag{ //nolint:exhaustive // the parts of a table alone
		dom.Table: append(groups, dom.Caption),
		dom.Thead: {dom.Tr},
		dom.Tbody: {dom.Tr},
		dom.Tfoot: {dom.Tr},
		dom.Tr:    {dom.Td, dom.Th},
	}

	whole := true
	dom.Walk(table, func(n *dom.Node) bool {
		wanted, isPart := inside[partTag(n)]
		if !isPart {
			return false
		}
		for child := range dom.ChildrenOf(n) {
			whole = whole && slices.Contains(wanted, partTag(child))
		}

		return whole
	})

	return whole
}

// writtenName is the name n is written under.
func writtenName(n *dom.Node) string {
	tag := writtenAs(n)
	if tag == dom.Unknown || tag == dom.TagOf(n) {
		return n.TagName()
	}

	return tag.String()
}

// typeOf is the type Chrome's input needs to do what n does: what it says, else its
// behaviour's.
func typeOf(n *dom.Node) string {
	if typ, said := n.Attr("type"); said {
		return typ
	}
	switch dom.BehaviourOf(n) { //nolint:exhaustive // the others need none
	case dom.Check:
		return checkboxType
	case dom.Range:
		return "range"
	}

	return ""
}

// standIns are the names of d's elements that are written under others, each with those.
func standIns(d *ui.Document) map[string][]string {
	names := map[string][]string{}
	dom.Walk(d.Body(), func(n *dom.Node) bool {
		if n.IsText() {
			return false
		}

		own, written := n.TagName(), writtenName(n)
		if own != written && !slices.Contains(names[own], written) {
			names[own] = append(names[own], written)
		}

		return true
	})

	return names
}

// bareStandIns takes from the stand-ins what Chrome's own sheet gives their tags, under
// every rule of the page, but for what cuts a picture to its box, which ui does to each.
const bareStandIns = "@layer ember-stand-ins {\n" +
	"[" + nameMark + "] { all: unset; }\n" +
	"img[" + nameMark + "] { overflow: clip; overflow-clip-margin: content-box; }\n" +
	"}\n"

// middleOfChoice is what puts the text of a select's stand-in in its middle, where n's
// align-content does here: Chrome heeds only a select's align-items.
func middleOfChoice(n *dom.Node) string {
	st := dom.Data(n).Style
	if st == nil || writtenAs(n) != dom.Select || dom.TagOf(n) == dom.Select {
		return ""
	}
	if st.AlignContent.Position() != computed.AlignCenter {
		return ""
	}

	return "align-items: center"
}

// typeSelectors finds the type selectors of a rule's prelude, skipping the attribute
// selectors, whose values may read as one.
var typeSelectors = regexp.MustCompile(`\[[^\]]*\]|(^|[\s,>+~(])([a-zA-Z][\w-]*)`)

// renamed has the type selectors of css match the page's elements by their own names: a
// stand-in's finds what was called so, and a tag's leaves alone the elements it stands in
// for. Neither changes what the selector weighs.
func renamed(css string, names map[string][]string) string {
	if len(names) == 0 {
		return css
	}

	borrowed := map[string]bool{}
	for _, tags := range names {
		for _, tag := range tags {
			borrowed[tag] = true
		}
	}

	selector := func(match string) string {
		parts := typeSelectors.FindStringSubmatch(match)
		before, name := parts[1], parts[2]
		if tags := names[name]; len(tags) > 0 {
			return before + ":is(" + strings.Join(tags, ", ") + "):where([" + nameMark + `="` + name + `"])`
		}
		if borrowed[name] {
			return before + name + ":where(:not([" + nameMark + "]))"
		}

		return match
	}

	return preludes(css, func(prelude string) string {
		return typeSelectors.ReplaceAllStringFunc(prelude, selector)
	})
}

// preludes is css with edit made to the selectors of its rules, their declarations and the
// at-rules left as they are.
func preludes(css string, edit func(string) string) string {
	var written strings.Builder
	start := 0
	for at, c := range css {
		switch c {
		case ';', '}':
			written.WriteString(css[start : at+1])
			start = at + 1
		case '{':
			prelude := css[start:at]
			if !strings.HasPrefix(strings.TrimSpace(prelude), "@") {
				prelude = edit(prelude)
			}
			written.WriteString(prelude + "{")
			start = at + 1
		}
	}

	return written.String() + css[start:]
}
