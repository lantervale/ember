package ui

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

func TestHoverReview(t *testing.T) {
	for name, sheet := range map[string]string{
		"before leaves, none":     "p::before { content: 'xx-'; } p:hover::before { display: none; }",
		"before leaves, content":  "p::before { content: 'xx-'; position: absolute } p:hover::before { content: none; }",
		"after leaves":            "p::after { content: 'xx-'; } p:hover::after { content: none; }",
		"before abs leaves":       "p::before { content: 'xx-'; position: absolute; color: red } p:hover::before { display: none; }",
		"marker leaves":           "p { display: list-item; margin-left: 30px } p:hover::marker { content: ''; }",
		"first letter":            "p::first-letter { color: blue } p:hover::first-letter { color: red; }",
		"first letter comes":      "p:hover::first-letter { color: red; }",
		"first line":              "p::first-line { color: blue } p:hover::first-line { color: red; }",
		"first line comes":        "p:hover::first-line { color: red; }",
		"custom property":         "b { color: var(--c, black) } p:hover { --c: red; }",
		"style query":             "p:hover { --c: 1; } @container style(--c: 1) { b { color: red } }",
		"sibling before leaves":   "p::before { content: 'xx-'; } p:hover + p::before { content: none; }",
		"ancestor":                "body:has(p:nth-child(even):hover) p::before { content: 'a' }",
		"counter":                 "body { counter-reset: n } p:hover { counter-increment: n } b::after { content: counter(n) }",
		"transition of before":    "p::before { content: 'xx'; color: blue; transition: color .2s } p:hover::before { color: red; }",
		"animation of before":     "@keyframes k { from { color: red } to { color: blue } } p::before { content: 'xx' } p:hover::before { animation: k .3s }",
		"column rule, outline":    "p:hover { outline: 2px solid red }",
		"cursor":                  "p:hover { cursor: pointer }",
		"before none to content":  "p:hover b::before { content: 'x' } p b::before { content: none }",
		"not hover before leaves": "p:not(:hover)::before { content: 'xx-'; }",
	} {
		t.Run(name, func(t *testing.T) {
			checkKept(t)
			page, win, w := wheeledPage(t, sheet, 60)
			for _, p := range page.Body().Children() {
				p.Append(B(Text(" and more")))
			}
			w.RunFrames(3)
			for range 9 {
				win.Input().AddPreciseWheel(geom.V2(0, 3))
				w.RunFrames(1)
			}
			w.RunFrames(2)
			for i := range 12 {
				win.Input().SetMouse(geom.V2(350, float32(20+i*20)))
				w.RunFrames(1)
			}
			w.RunFrames(2)
			win.Input().SetPointerInside(false)
			w.RunFrames(3)
		})
	}
}
