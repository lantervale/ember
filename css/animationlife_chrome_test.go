//go:build chrome

package css_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAnAnimationsChangesStartNoTransitionAsInChrome has classes come and go on an element with
// a transition of all that they and an animation change, with seconds between them. After each
// step it is as in Chrome: what the animation changes, as it begins, goes on, ends or is taken
// away, starts no transition, and one that ran before it goes on under it.
func TestAnAnimationsChangesStartNoTransitionAsInChrome(t *testing.T) {
	const page = `
		@property --c { syntax: "<color>"; inherits: false; initial-value: black; }

		@keyframes all {
			from { width: 1000px; --c: red; color: red; opacity: 0.1; }
			to { width: 2000px; --c: blue; color: blue; opacity: 0.2; }
		}

		.changes {
			width: 100px;
			--c: rgb(0, 0, 0);
			color: rgb(0, 0, 0);
			opacity: 1;
			transition: width 10s linear, --c 10s linear, color 10s linear, opacity 10s linear;
		}

		.on { width: 500px; --c: rgb(100, 100, 100); color: rgb(200, 0, 0); opacity: 0.5; }
		.off { width: 300px; --c: rgb(0, 200, 0); color: rgb(0, 200, 0); opacity: 0.7; }
		.short { animation: all 4s linear; }
		.long { animation: all 40s linear; }
		.filled { animation: all 4s linear both; }
	`
	for name, steps := range map[string]string{
		"a class under an animation that ends":       "+short 1 +on 1 1 1 1 1",
		"a class with its animation":                 "1 +on +short, 1 2 2 2",
		"an animation joins a transition":            "+on 2 +short 1 2 2 2",
		"taken away":                                 "+long 2 -long 1 2",
		"taken away after a class":                   "+long 1 +on 1 -long 1 2",
		"taken away with its class":                  "+on +long, 2 -on -long, 1 2",
		"taken away as a class comes":                "+long 2 -long +on, 1 2",
		"a class after the end":                      "+short 5 1 +on 1 2",
		"filled, then taken away":                    "+filled 5 -filled 1 2",
		"a class while both run":                     "+on 2 +long 1 +off 1 -long 1 2",
		"joins a transition and leaves it":           "+on 2 +long 1 -long 1 2",
		"after a transition that was sent elsewhere": "+on 1 +off 1 +short 1 5",
	} {
		words := strings.Fields(steps)
		for upto := range words {
			done := words[:upto+1]
			t.Run(name+": "+strings.Join(done, " "), func(t *testing.T) {
				playsAsInChrome(t, page, done)
			})
		}
	}
}

// playsAsInChrome does steps to an element, in Chrome and in ember, and compares what it shows:
// a class that comes or goes, with the one after it unless a comma or nothing follows, or
// seconds that pass.
func playsAsInChrome(t *testing.T, page string, steps []string) {
	t.Helper()
	d := usual.Document()
	css.AddSheet(d, page)
	n := html.Div(ui.Class("changes"))
	d.Body().Append(n)
	tr := css.NewTransitions()
	tr.Compute(d.HTML(), d.Sheets())

	var script strings.Builder
	script.WriteString(`
		const changes = document.querySelector(".changes");
		const look = () => getComputedStyle(changes).width + getComputedStyle(changes).opacity;
		const pass = seconds => {
			for (const a of document.getAnimations()) {
				a.pause();
				a.currentTime = (a.currentTime || 0) + seconds * 1000;
			}
			look();
		};
		look();
	`)
	var play []func()
	look := func() { tr.Compute(d.HTML(), d.Sheets()) }
	for i, step := range steps {
		seconds, notTime := strconv.ParseFloat(step, 32)
		if notTime == nil {
			fmt.Fprintf(&script, "pass(%v);\n", seconds)
			play = append(play, func() { tr.Step(float32(seconds)) }, look)
			continue
		}

		class := strings.Trim(step, "+-,")
		if step[0] == '+' {
			fmt.Fprintf(&script, "changes.classList.add(%q);\n", class)
			play = append(play, func() { n.AddClass(class) })
		} else {
			fmt.Fprintf(&script, "changes.classList.remove(%q);\n", class)
			play = append(play, func() { n.RemoveClass(class) })
		}
		together := i+1 < len(steps) && strings.ContainsAny(steps[i+1], "+-") && !strings.HasSuffix(step, ",")
		if !together {
			script.WriteString("look();\n")
			play = append(play, look)
		}
	}
	then := func() {
		for _, step := range play {
			step()
		}
	}
	props := varsCompared([]string{"--c"})
	for _, name := range []string{"width", "color", "opacity"} {
		props[name] = everything[name]
	}
	shown := func(n *dom.Node) *computed.Computed { return dom.Data(n).Shown }

	matchChromeShown(t, d, props, 2, script.String(), then, shown)
}
