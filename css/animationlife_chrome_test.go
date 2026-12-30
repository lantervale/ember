//go:build chrome

package css_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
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
	lives := map[string]string{
		"a class under an animation that ends":       "+short 1 +on 1 1 1 1 1",
		"a class with its animation":                 "1 +on +short, 1 2 2 2",
		"an animation joins a transition":            "+on 2 +short 1 2 2 2",
		"taken away":                                 "+long 2 -long 1 2",
		"taken away after a class":                   "+long 1 +on 1 -long 1 2",
		"taken away with its class":                  "+on +long, 2 -on -long, 1 2",
		"taken away as a class comes":                "+long 2 -long +on, 1 2",
		"a class after the end":                      "+short 5 1 +on 1 2",
		"a class long after it was taken away":       "+long 2 -long 1 1 1 +on 1 2",
		"filled, then taken away":                    "+filled 5 -filled 1 2",
		"a class while both run":                     "+on 2 +long 1 +off 1 -long 1 2",
		"joins a transition and leaves it":           "+on 2 +long 1 -long 1 2",
		"after a transition that was sent elsewhere": "+on 1 +off 1 +short 1 5",
	}
	var played []string
	for _, steps := range lives {
		words := strings.Fields(steps)
		for upto := range words {
			played = append(played, strings.Join(words[:upto+1], " "))
		}
	}

	element := func() *ui.Node { return html.Div(ui.Class("changes")) }
	d := usual.Document()
	css.AddSheet(d, page)
	var script strings.Builder
	script.WriteString(`
		const look = e => getComputedStyle(e).width + getComputedStyle(e).opacity;
		const pass = (e, seconds) => {
			for (const a of e.getAnimations()) {
				a.pause();
				a.currentTime = (a.currentTime || 0) + seconds * 1000;
			}
			look(e);
		};
		const all = document.querySelectorAll(".changes");
		all.forEach(look);
	`)
	for i, steps := range played {
		d.Body().Append(element())
		fmt.Fprintf(&script, "{ const e = all[%d]; %s }\n", i, inChrome(steps))
	}
	names := []string{"--c", "color", "opacity", "width"}
	want, err := uichrome.StylesAfter(d, geom.V2(800, 600), names, script.String())
	require.NoError(t, err)

	props := varsCompared([]string{"--c"})
	for _, name := range names[1:] {
		props[name] = everything[name]
	}
	for i, steps := range played {
		// time passes for one element alone, so each has a page of its own here
		alone := usual.Document()
		css.AddSheet(alone, page)
		n := element()
		alone.Body().Append(n)
		play(alone, n, steps)

		for _, name := range names {
			ours := props[name](dom.Data(n).Shown)
			assert.True(t, same(name, ours, want[2+i][name]), "%s: %s is %s, in Chrome %s", steps, name, ours, want[2+i][name])
		}
	}
}

// step is one of the steps of a life: seconds that pass, or a class that comes or goes, and
// whether the style is asked for after it.
type step struct {
	seconds float32
	class   string
	comes   bool
	looks   bool
}

// stepsOf reads the steps of a life: seconds, or a class after + or -, which changes together
// with the class after it, unless a comma stands between them.
func stepsOf(life string) []step {
	words := strings.Fields(life)
	steps := make([]step, len(words))
	for i, word := range words {
		seconds, notTime := strconv.ParseFloat(word, 32)
		if notTime == nil {
			steps[i] = step{seconds: float32(seconds), looks: true}
			continue
		}
		together := i+1 < len(words) && strings.ContainsAny(words[i+1], "+-") && !strings.HasSuffix(word, ",")
		steps[i] = step{class: strings.Trim(word, "+-,"), comes: word[0] == '+', looks: !together}
	}

	return steps
}

func inChrome(life string) string {
	var script strings.Builder
	for _, s := range stepsOf(life) {
		switch {
		case s.class == "":
			fmt.Fprintf(&script, "pass(e, %v); ", s.seconds)
		case s.comes:
			fmt.Fprintf(&script, "e.classList.add(%q); ", s.class)
		default:
			fmt.Fprintf(&script, "e.classList.remove(%q); ", s.class)
		}
		if s.looks {
			script.WriteString("look(e); ")
		}
	}

	return script.String()
}

func play(d *ui.Document, n *ui.Node, life string) {
	tr := css.NewTransitions()
	tr.Compute(d.HTML(), d.Sheets())
	for _, s := range stepsOf(life) {
		switch {
		case s.class == "":
			tr.Step(s.seconds)
		case s.comes:
			n.AddClass(s.class)
		default:
			n.RemoveClass(s.class)
		}
		if s.looks {
			tr.Compute(d.HTML(), d.Sheets())
		}
	}
}
