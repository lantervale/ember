package css

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// heldTexts are the values each longhand of heldValues is given.
func heldTexts() map[string][]string {
	return map[string][]string{
		"backface-visibility":  {"visible", "hidden"},
		"box-decoration-break": {"slice", "clone"},
		"caption-side":         {"top", "bottom"},
		"content-visibility":   {"visible", "auto", "hidden"},
		"direction":            {"ltr", "rtl"},
		"display": {
			"none", "block", "inline", "inline-block", "flex", "inline-flex", "grid", "inline-grid", "contents",
			"flow-root", "list-item", "table", "inline-table", "table-row", "table-cell", "table-row-group",
			"table-header-group", "table-footer-group", "table-column", "table-column-group", "table-caption",
			"-webkit-box", "-webkit-inline-box", "ruby", "ruby-text",
		},
		"flex-direction":        {"row", "row-reverse", "column", "column-reverse"},
		"flex-wrap":             {"nowrap", "wrap", "wrap-reverse"},
		"image-rendering":       {"auto", "pixelated"},
		"isolation":             {"auto", "isolate"},
		"mix-blend-mode":        {"normal", "multiply", "screen", "overlay", "darken", "plus-lighter", "hue"},
		"object-fit":            {"fill", "contain", "cover", "none", "scale-down"},
		"opacity":               {"0", "1", "0.5", "50%", "2", "-1", "0.123456789", "calc(1 / 3)"},
		"order":                 {"0", "3", "-3", "calc(1.6 * 2)"},
		"overflow-x":            {"visible", "hidden", "clip", "auto", "scroll"},
		"overflow-y":            {"visible", "hidden", "clip", "auto", "scroll"},
		"overscroll-behavior-x": {"auto", "contain", "none"},
		"overscroll-behavior-y": {"auto", "contain", "none"},
		"position":              {"static", "relative", "absolute", "fixed", "sticky"},
		"table-layout":          {"auto", "fixed"},
		"text-align":            {"start", "end", "left", "right", "center", "justify", "-webkit-center"},
		"text-transform":        {"none", "uppercase", "lowercase", "capitalize", "uppercase full-width"},
		"unicode-bidi":          {"normal", "embed", "isolate", "bidi-override", "isolate-override", "plaintext"},
		"visibility":            {"visible", "hidden", "collapse"},
		"word-break":            {"normal", "break-all", "keep-all", "break-word"},
		"z-index":               {"auto", "0", "7", "-7", "calc(1.6 * 2)"},
	}
}

// heldPlace is where a value is read: an element of tag, of its own declarations,
// under a parent of its.
type heldPlace struct {
	tag         dom.Tag
	parent, own string
}

func heldPlaces() []heldPlace {
	places := []heldPlace{
		{dom.Div, "display: flex", ""},
		{dom.Div, "display: inline", "float: left"},
		{dom.Span, "display: grid", "position: absolute"},
		{dom.Div, "", "overflow-x: scroll"},
		{dom.Div, "", "overflow-y: hidden"},
		{dom.Div, "", "overflow-y: clip"},
		{dom.Div, "overflow: hidden auto", "overflow-x: inherit"},
		{dom.Div, "direction: rtl; writing-mode: vertical-rl", ""},
		{dom.Div, "visibility: hidden; text-align: end; word-break: keep-all", ""},
		{dom.Div, "text-transform: uppercase; caption-side: bottom", "display: contents"},
		{dom.Div, "", "display: none"},
		{dom.Div, "display: none", ""},
	}
	tags := []dom.Tag{
		dom.Div, dom.Span, dom.Button, dom.Input, dom.Textarea, dom.Select,
		dom.Img, dom.Table, dom.Td, dom.Th, dom.Li, dom.Body,
	}
	for _, tag := range tags {
		places = append(places, heldPlace{tag: tag})
	}

	return places
}

// bothWays compares the value the style of n holds of the longhand name with the one its
// cascade gives.
func bothWays(t *testing.T, tr *cascade.Transitions, n *dom.Node, name, where string) {
	t.Helper()
	element := tr.Element(n)
	held, isHeld := heldValue(element, name)
	given, _ := inspect(element).ComputedValue(name)

	if name == computed.PropDisplay && !isHeld {
		return
	}

	assert.True(t, isHeld, "%s: %s is not held", where, name)
	assert.Equal(t, given, held, "%s: %s", where, name)
}

// Each longhand written from the style reads as the cascade gives it, for each of its
// values and the keywords of the cascade, wherever the element stands.
func TestHeldValuesReadAsTheCascadeGivesThem(t *testing.T) {
	t.Parallel()
	texts := heldTexts()
	assert.ElementsMatch(t, slices.Collect(maps.Keys(heldValues)), slices.Collect(maps.Keys(texts)))

	for name, values := range texts {
		for _, value := range append(values, "", "inherit", "initial", "unset", "var(--none)", "var(--some)") {
			some := values[len(values)-1]
			src := ""
			if value != "" {
				src = fmt.Sprintf(".x { --some: %s; %s: %s; }", some, name, value)
			}

			places := heldPlaces()
			read := make([]*dom.Node, len(places))
			parents := make([]*dom.Node, len(places))
			for i, place := range places {
				read[i] = el(place.tag, "", "x")
				read[i].SetAttr("style", place.own)
				parents[i] = el(dom.Div, "")
				parents[i].SetAttr("style", place.parent)
				parents[i].Append(read[i])
			}
			root := page(parents...)
			tr := NewTransitions()
			tr.BrowserSheets()
			tr.SetMedia(Media{Width: 800, Height: 600})
			tr.Compute(root, []*Sheet{sheet(t, src)})

			for i, place := range places {
				where := fmt.Sprintf("%s in <%s style=%q> under %q", value, place.tag, place.own, place.parent)
				bothWays(t, tr, read[i], name, where)
			}
			bothWays(t, tr, root, name, value+" on the root")
		}
	}
}

// The display of a box that one word alone lays out is held.
func TestAPlainDisplayIsHeld(t *testing.T) {
	t.Parallel()
	words := []string{
		"none", "block", "inline", "inline-block", "flex", "inline-flex", "grid", "inline-grid", "contents",
	}
	for _, word := range words {
		box := el(dom.Div, "")
		box.SetAttr("style", "display: "+word)
		tr := NewTransitions()
		tr.Compute(page(box), []*Sheet{sheet(t, "")})

		text, isHeld := heldValue(tr.Element(box), computed.PropDisplay)

		assert.True(t, isHeld, word)
		assert.Equal(t, word, text)
	}
}

// A value that an animation or a transition moves is written as it stands.
func TestHeldValuesReadAsTheyMove(t *testing.T) {
	t.Parallel()
	for name, values := range heldTexts() {
		if !cascade.Animates(name) {
			continue
		}
		from, to := values[0], values[1]
		src := fmt.Sprintf(`
@keyframes k {
	from {
		%[1]s: %[2]s;
	}

	to {
		%[1]s: %[3]s;
	}
}

.animated {
	animation: k 10s linear;
}

.turning {
	%[1]s: %[2]s;
	transition: %[1]s 10s linear allow-discrete;
}

.turning.on {
	%[1]s: %[3]s;
}
`, name, from, to)
		animated, turning := el(dom.Div, "", "animated"), el(dom.Div, "", "turning")
		child := el(dom.Span, "")
		animated.Append(child)
		root, sheets := page(animated, turning), []*Sheet{sheet(t, src)}
		tr := NewTransitions()
		tr.Compute(root, sheets)
		turning.AddClass("on")
		tr.Compute(root, sheets)

		for _, at := range []string{"2", "4", "7"} {
			tr.Step(2)
			tr.Compute(root, sheets)
			for _, n := range []*dom.Node{animated, turning, child} {
				where := fmt.Sprintf("%s to %s, at %s, .%s", from, to, at, strings.Join(dom.ClassNames(n), "."))
				bothWays(t, tr, n, name, where)
			}
		}
	}
}
