package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// TestAFieldOfAPageHoldsANumberOrADateAlone gives each value the four ways a page can. The answers
// are Chrome 158's, the same in all four.
func TestAFieldOfAPageHoldsANumberOrADateAlone(t *testing.T) {
	ways := map[string]func(t *testing.T, kind, value string) (*live, *ui.Node){
		"written by a script": func(t *testing.T, kind, value string) (*live, *ui.Node) {
			t.Helper()
			n := html.Input(ui.Type(kind))
			l := spacePage(t, n)
			l.doc.SetValue(n, value)

			return l, n
		},
		"in the markup": func(t *testing.T, kind, value string) (*live, *ui.Node) {
			t.Helper()
			n := html.Input(ui.Type(kind), ui.Value(value))

			return spacePage(t, n), n
		},
		"as a text that changes type": func(t *testing.T, kind, value string) (*live, *ui.Node) {
			t.Helper()
			n := html.Input(ui.Type("text"))
			l := spacePage(t, n)
			l.doc.SetValue(n, value)
			n.SetAttr("type", kind)

			return l, n
		},
		"as a search that changes type": func(t *testing.T, kind, value string) (*live, *ui.Node) {
			t.Helper()
			n := html.Input(ui.Type("search"))
			l := spacePage(t, n)
			l.doc.SetValue(n, value)
			n.SetAttr("type", kind)

			return l, n
		},
	}
	for kind, held := range heldInChrome() {
		for value, want := range held {
			for way, give := range ways {
				t.Run(kind+" "+value+", "+way, func(t *testing.T) {
					l, n := give(t, kind, value)
					l.frames(1)

					assert.Equal(t, want, l.doc.Value(n))
				})
			}
		}
	}
}

// heldInChrome is, by the type of a field, what it holds of each value.
func heldInChrome() map[string]map[string]string {
	return map[string]map[string]string{
		"number": {
			"x":        "",
			" 5":       "",
			"5 ":       "",
			"+5":       "",
			"5.":       "",
			".5":       ".5",
			"-.5":      "-.5",
			"-":        "",
			"1e":       "",
			"1e2":      "1e2",
			"1E+2":     "1E+2",
			"1e400":    "",
			"-1e400":   "",
			"007":      "007",
			"-0":       "-0",
			"0x10":     "",
			"NaN":      "",
			"Infinity": "",
			"1,5":      "",
			"":         "",
		},
		"date": {
			"2026-12-29":       "2026-12-29",
			"2026-02-29":       "",
			"2024-02-29":       "2024-02-29",
			"2026-02-30":       "",
			"0000-01-01":       "",
			"0001-01-01":       "0001-01-01",
			"26-1-1":           "",
			"2026-1-1":         "",
			"12026-01-01":      "12026-01-01",
			"275760-09-13":     "275760-09-13",
			"275760-09-14":     "",
			"2026-00-01":       "",
			"2026-13-01":       "",
			"2026-12-00":       "",
			"2026-12-29T10:00": "",
			"-2026-01-01":      "",
		},
		"month": {
			"2026-12":   "2026-12",
			"2026-13":   "",
			"2026-00":   "",
			"2026-1":    "",
			"0000-01":   "",
			"275760-09": "275760-09",
			"275760-10": "",
		},
		"week": {
			"2026-W01":   "2026-W01",
			"2026-W53":   "2026-W53",
			"2026-W54":   "",
			"2025-W53":   "",
			"2026-W00":   "",
			"2026-w01":   "",
			"2026-W1":    "",
			"275760-W37": "275760-W37",
			"275760-W38": "",
		},
		"time": {
			"10:00":         "10:00",
			"24:00":         "",
			"23:59":         "23:59",
			"10:60":         "",
			"10:00:00":      "10:00:00",
			"10:00:30":      "10:00:30",
			"10:00:60":      "",
			"10:00:30.5":    "10:00:30.5",
			"10:00:30.500":  "10:00:30.500",
			"10:00:30.1234": "",
			"10:00:00.000":  "10:00:00.000",
			"1:00":          "",
			"10:00:30.":     "",
		},
		"datetime-local": {
			"2026-12-29T10:00":        "2026-12-29T10:00",
			"2026-12-29 10:00":        "2026-12-29T10:00",
			"2026-12-29T10:00:00":     "2026-12-29T10:00",
			"2026-12-29T10:00:30":     "2026-12-29T10:00:30",
			"2026-12-29T10:00:30.500": "2026-12-29T10:00:30.5",
			"2026-12-29T10:00:00.000": "2026-12-29T10:00",
			"2026-12-29t10:00":        "",
			"2026-02-30T10:00":        "",
			"2026-12-29":              "",
			"2026-12-29T24:00":        "",
			"2026-12-29T10:00Z":       "",
			"2026-12-29  10:00":       "",
		},
	}
}

func TestAGamesFieldHoldsWhatItIsGiven(t *testing.T) {
	n := html.Input(ui.Type("number"))
	l := liveDoc(t, n)

	l.doc.SetValue(n, "none")

	assert.Equal(t, "none", l.doc.Value(n))
}
