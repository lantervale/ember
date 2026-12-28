package main

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// option is what a program asks of a part, or the state the part is in: args made anew for
// each part, as an element goes in one alone, and the states held on it.
type option struct {
	args   func() []ui.Arg
	states dom.State
}

// tried are the options of a part in container.
func tried(container string) map[string]option {
	all := states()
	if forLooks(container) {
		maps.Copy(all, asked())
	}
	if container == alone {
		maps.Copy(all, together())
	}

	return all
}

// states are what a part is in, and the tooltip on it.
func states() map[string]option {
	all := map[string]option{
		"":        {},
		"hovered": {states: dom.Hover},
		"pressed": {states: dom.Hover | dom.Active},
		"focused": {states: dom.Focus | dom.FocusVisible},
		"Tooltip": {args: func() []ui.Arg { return []ui.Arg{kit.Tooltip(kit.Label("tip"))} }},
		"Tooltip, focused": {
			args:   func() []ui.Arg { return []ui.Arg{kit.Tooltip(kit.Label("tip", kit.Below()))} },
			states: dom.Focus | dom.FocusVisible,
		},
	}
	for name, value := range attributes() {
		all["["+name+"]"] = option{args: func() []ui.Arg { return []ui.Arg{ui.Attr(name, value)} }}
	}

	return all
}

// asked are the looks a program asks for, by a function of the kit or by a class.
func asked() map[string]option {
	all := map[string]option{}
	for name, look := range looks() {
		all[name] = option{args: func() []ui.Arg { return []ui.Arg{look()} }}
	}
	for _, class := range []string{"kit-bold", "kit-italic", "kit-glow", "kit-card", "kit-view-toggle", "kit-places"} {
		all["class "+class] = option{args: func() []ui.Arg { return []ui.Arg{ui.Class(class)} }}
	}

	return all
}

func looks() map[string]func() ui.Arg {
	return map[string]func() ui.Arg{
		"Caps": kit.Caps, "FormLabel": kit.FormLabel, "AlertTitle": kit.AlertTitle, "AlertMessage": kit.AlertMessage,
		"Wrap": kit.Wrap, "Truncate": kit.Truncate, "Center": kit.Center, "Right": kit.Right,
		"AlignStart": kit.AlignStart, "AlignCenter": kit.AlignCenter, "AlignEnd": kit.AlignEnd,
		"JustifyStart": kit.JustifyStart, "JustifyCenter": kit.JustifyCenter,
		"JustifyEnd": kit.JustifyEnd, "JustifyBetween": kit.JustifyBetween,
		"Expand": kit.Expand, "Fill": kit.Fill, "Body": kit.Body, "Below": kit.Below, "Left": kit.Left,
		"Segmented": kit.Segmented, "Checked": kit.Checked, "Compact": kit.Compact,
		"Keep": kit.Keep, "KeepAspect": kit.KeepAspect, "KeepAspectCovered": kit.KeepAspectCovered,
		"Divider": kit.Divider, "Vertical": kit.Vertical, "Primary": kit.Primary, "Destructive": kit.Destructive,
		"NoWrap": kit.NoWrap, "Search": kit.Search, "NoHeader": kit.NoHeader,
	}
}

func attributes() map[string]string {
	const yes = "true"

	return map[string]string{
		"disabled":       "",
		"readonly":       "",
		"hidden":         "",
		"aria-disabled":  yes,
		"aria-selected":  yes,
		"aria-checked":   yes,
		"data-zoomed":    "",
		"data-placed":    "",
		"data-minimised": "",
	}
}

// together are the states and the options that act as one, two at a time: a window zoomed and
// minimised, a tooltip on what is disabled.
func together() map[string]option {
	all := states()
	maps.Copy(all, asked())
	acting := []string{"hovered", "pressed", "focused", "Tooltip", "Checked", "Compact", "Segmented", "Fill"}
	for name := range attributes() {
		acting = append(acting, "["+name+"]")
	}
	slices.Sort(acting)

	pairs := map[string]option{}
	for i, first := range acting {
		for _, second := range acting[i+1:] {
			pairs[first+" and "+second] = both(all[first], all[second])
		}
	}

	return pairs
}

func both(first, second option) option {
	return option{
		args:   func() []ui.Arg { return append(first.given(), second.given()...) },
		states: first.states | second.states,
	}
}

// given is the args of the option, none for a state alone.
func (o option) given() []ui.Arg {
	if o.args == nil {
		return nil
	}

	return o.args()
}
