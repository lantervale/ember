package main

import (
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

func options() map[string]option {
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
	for name, look := range looks() {
		all[name] = option{args: func() []ui.Arg { return []ui.Arg{look()} }}
	}
	for _, class := range []string{"kit-bold", "kit-italic", "kit-glow", "kit-card", "kit-view-toggle", "kit-places"} {
		all["class "+class] = option{args: func() []ui.Arg { return []ui.Arg{ui.Class(class)} }}
	}
	for name, value := range attributes() {
		all["["+name+"]"] = option{args: func() []ui.Arg { return []ui.Arg{ui.Attr(name, value)} }}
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
		"NoWrap": kit.NoWrap, "Search": kit.Search,
	}
}

func attributes() map[string]string {
	return map[string]string{
		"disabled":       "",
		"readonly":       "",
		"hidden":         "",
		"aria-disabled":  "true",
		"aria-selected":  "true",
		"aria-checked":   "true",
		"data-zoomed":    "",
		"data-placed":    "",
		"data-minimised": "",
	}
}
