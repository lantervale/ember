package ui_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// A transition that runs is cancelled once transition-property names its property no more, and
// goes on whatever else becomes of the declaration, its time included. The answers are Chrome
// 158's.
func TestATransitionRunsWhileItsPropertyIsNamed(t *testing.T) {
	type values struct{ from, to, end string }
	properties := map[string]values{
		"width":       {"100px", "200px", "200px"},
		"margin-left": {"100px", "200px", "200px"},
		"opacity":     {"0.1", "0.5", "0.5"},
		"transform":   {"translateX(100px)", "translateX(200px)", "matrix(1, 0, 0, 1, 200, 0)"},
	}
	kept := map[string]func(property string) string{
		"with no declaration":       func(string) string { return "" },
		"with no time":              func(property string) string { return "transition: " + property + " 0s" },
		"with another time":         func(property string) string { return "transition: " + property + " 9s" },
		"with a time that is past":  func(property string) string { return "transition: " + property + " 0s -1s" },
		"named with others":         func(property string) string { return "transition: color 1s, " + property + " 0s" },
		"with all of them, no time": func(string) string { return "transition: all 0s" },
	}
	cancelled := map[string]func(string) string{
		"with none":      func(string) string { return "transition: none" },
		"with another":   func(string) string { return "transition: color 5s" },
		"with no longer": func(string) string { return "transition-property: height; transition-duration: 5s" },
	}

	for property, value := range properties {
		for _, first := range []string{property, "all"} {
			run := func(t *testing.T, then string) (string, []ui.TransitionCanceled) {
				t.Helper()
				box := html.Div()
				l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets()}, box)
				box.SetAttr("style", property+": "+value.from+"; color: red")
				l.frames(2)
				box.SetAttr("style", property+": "+value.to+"; color: red; transition: "+first+" 5s linear")
				l.frames(10)
				var told world.Reader[ui.TransitionCanceled]
				_ = slices.Collect(told.Read(l.w))

				box.SetAttr("style", property+": "+value.to+"; color: red; "+then)
				var cancels []ui.TransitionCanceled
				for range 2 {
					l.frames(1)
					cancels = slices.AppendSeq(cancels, told.Read(l.w))
				}
				shown, _ := css.ComputedValue(l.doc, box, property)

				return shown, cancels
			}

			for name, then := range kept {
				t.Run(property+" of "+first+", "+name, func(t *testing.T) {
					shown, told := run(t, then(property))

					assert.NotEqual(t, value.end, shown, "it runs on")
					assert.Empty(t, told)
				})
			}
			for name, then := range cancelled {
				t.Run(property+" of "+first+", "+name, func(t *testing.T) {
					shown, told := run(t, then(property))

					assert.Equal(t, value.end, shown)
					if assert.Len(t, told, 1) {
						assert.Equal(t, property, told[0].Property)
					}
				})
			}
		}
	}
}

// More of what stops a running transition, or does not, with the value shown 10 frames of 60 into
// its second and the elapsed time it is cancelled at.
func TestATransitionIsCancelledWhereItStands(t *testing.T) {
	const registered = `@property --size { syntax: "<length>"; inherits: false; initial-value: 0px; }
		div { width: var(--size); }`

	for name, c := range map[string]struct {
		before, moving, after, property string
		runs                            bool
		shown                           string
		told                            []ui.TransitionCanceled
	}{
		"in its delay": {
			before: "width: 100px", moving: "width: 200px; transition: width 1s linear 5s",
			after: "width: 200px; transition: none", property: "width",
			shown: "200px", told: []ui.TransitionCanceled{{Property: "width", Elapsed: 0}},
		},
		"its value given back": {
			before: "width: 100px", moving: "width: 200px; transition: width 1s linear",
			after: "width: 100px; transition: none", property: "width",
			shown: "100px", told: []ui.TransitionCanceled{{Property: "width", Elapsed: 1. / 6}},
		},
		"of a shorthand narrowed to another side": {
			before: "margin: 0px", moving: "margin: 0 0 0 60px; transition: margin 1s linear",
			after: "margin: 0 0 0 60px; transition: margin-right 1s", property: "margin-left",
			shown: "60px", told: []ui.TransitionCanceled{{Property: "margin-left", Elapsed: 1. / 6}},
		},
		"of a shorthand narrowed to its side": {
			before: "margin: 0px", moving: "margin: 0 0 0 60px; transition: margin 1s linear",
			after: "margin: 0 0 0 60px; transition: margin-left 1s", property: "margin-left",
			runs: true, shown: "60px",
		},
		"of a custom property, then of all": {
			before: "--size: 100px", moving: "--size: 200px; transition: --size 1s linear",
			after: "--size: 200px; transition: all 1s", property: "width",
			runs: true, shown: "200px",
		},
		"of a custom property, then of none": {
			before: "--size: 100px", moving: "--size: 200px; transition: --size 1s linear",
			after: "--size: 200px; transition: none", property: "width",
			shown: "200px",
		},
	} {
		t.Run(name, func(t *testing.T) {
			box := html.Div()
			l := liveDocWith(t, []ui.DocumentOption{ui.BrowserSheets(), css.CSS(registered)}, box)
			box.SetAttr("style", c.before)
			l.frames(2)
			box.SetAttr("style", c.moving)
			l.frames(11)
			var told world.Reader[ui.TransitionCanceled]
			_ = slices.Collect(told.Read(l.w))

			box.SetAttr("style", c.after)
			var cancels []ui.TransitionCanceled
			for range 2 {
				l.frames(1)
				cancels = slices.AppendSeq(cancels, told.Read(l.w))
			}
			shown, _ := css.ComputedValue(l.doc, box, c.property)

			if c.runs {
				assert.NotEqual(t, c.shown, shown, "it runs on")
			} else {
				assert.Equal(t, c.shown, shown)
			}
			if assert.Len(t, cancels, len(c.told)) {
				for i, want := range c.told {
					assert.Equal(t, want.Property, cancels[i].Property)
					assert.InDelta(t, want.Elapsed, cancels[i].Elapsed, 0.02)
				}
			}
		})
	}
}
