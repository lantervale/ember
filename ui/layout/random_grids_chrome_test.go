//go:build chrome

package layout_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

type recorder struct {
	testing.TB
	lines []string
}

func (r *recorder) Errorf(f string, a ...any) { r.lines = append(r.lines, fmt.Sprintf(f, a...)) }

func TestRandomGrids(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("ZZ_N"))
	seed, _ := strconv.Atoi(os.Getenv("ZZ_SEED"))
	r := rand.New(rand.NewPCG(uint64(seed), 1))
	tracks := []string{"auto", "auto", "1fr", "0.5fr", "0.3fr", "2fr", "50px", "20%", "min-content", "max-content",
		"fit-content(60px)", "fit-content(30%)", "minmax(auto, 80px)", "minmax(min-content, 60px)", "minmax(0, 1fr)",
		"minmax(20px, auto)", "minmax(min-content, 1fr)", "minmax(auto, min-content)"}
	pick := func(l []string) string { return l[r.IntN(len(l))] }
	list := func() (string, int) {
		k := 1 + r.IntN(3)
		var l []string
		for range k {
			l = append(l, pick(tracks))
		}
		return strings.Join(l, " "), k
	}
	gridStyles := []string{"", "", "gap: 5px", "height: 200px", "min-height: 150px", "max-height: 60px", "width: 200px",
		"float: left", "position: absolute", "height: min-content", "align-content: start", "justify-content: start",
		"align-items: start", "padding: 4px", "width: min-content", "width: max-content", "min-width: 150px; float: left", "max-width: 90px; float: left", "min-width: 150px; width: min-content"}
	itemStyles := []string{"", "", "", "min-height: 0", "min-height: 1px", "min-width: 0", "overflow: hidden", "height: 50%",
		"height: 90px", "width: 70px", "padding: 6px", "margin: 7px", "min-height: 40px", "max-height: 30px",
		"align-self: start", "justify-self: start"}
	d := usual.Document(css.CSS(`
		body { margin: 0; font-size: 0; line-height: 0; }
		.room { position: relative; width: 400px; height: 300px; overflow: hidden; }
		.grid { display: grid; }
		i { display: inline-block; width: 30px; height: 20px; }
	`))
	how := make([]string, n)
	for g := range n {
		rows, nr := list()
		cols, nc := list()
		gs := []string{"grid-template-rows: " + rows, "grid-template-columns: " + cols, pick(gridStyles), pick(gridStyles)}
		grid := html.Div(ui.Class("grid"), css.Style(strings.Join(gs, "; ")))
		how[g] = strings.Join(gs, "; ")
		for range 1 + r.IntN(3) {
			st := []string{pick(itemStyles), pick(itemStyles)}
			if nr > 1 && r.IntN(4) == 0 {
				st = append(st, "grid-row: span 2")
			}
			if nc > 1 && r.IntN(4) == 0 {
				st = append(st, "grid-column: span 2")
			}
			style := strings.Join(st, "; ")
			item := html.Div(css.Style(style))
			var what string
			switch r.IntN(4) {
			case 0:
				what = "block 20x80"
				item.Append(html.Div(css.Style("width: 20px; height: 80px")))
			case 1:
				what = "block 120x220"
				item.Append(html.Div(css.Style("width: 120px; height: 220px")))
			case 2:
				k := 1 + r.IntN(8)
				what = fmt.Sprintf("%d words", k)
				for range k {
					item.Append(html.I())
				}
			case 3:
				what = "empty"
			}
			how[g] += "\n      [" + style + "] " + what
			grid.Append(item)
		}
		d.Body().Append(html.Div(ui.Class("room", "r"+strconv.Itoa(g)), grid))
	}
	rec := &recorder{TB: t}
	uichrome.Match(rec, d, geom.V2(1200, 800))
	re := regexp.MustCompile(`^html > body:0 > div:(\d+)\b`)
	off := map[int][]string{}
	stray := 0
	for _, l := range rec.lines {
		m := re.FindStringSubmatch(l)
		if m == nil {
			stray++
			if stray < 4 {
				t.Log("stray", l)
			}
			continue
		}
		g, _ := strconv.Atoi(m[1])
		off[g] = append(off[g], l)
	}
	class := func(h string) string {
		switch {
		case strings.Contains(h, "height: 50%"):
			return "1 height 50%"
		case strings.Contains(h, "grid-row: span 2"):
			return "2 span rows"
		case strings.Contains(strings.Split(h, ";")[0], "%"):
			return "3 percent row"
		case strings.Contains(strings.Split(h, ";")[1], "%"):
			return "4 percent column"
		case strings.Contains(h, "grid-column: span 2"):
			return "5 span columns"
		}
		return "6 none"
	}
	by := map[string][]int{}
	for g := range off {
		by[class(how[g])] = append(by[class(how[g])], g)
	}
	if p := os.Getenv("ZZ_OUT"); p != "" {
		var b strings.Builder
		for g := range off {
			fmt.Fprintln(&b, g)
		}
		os.WriteFile(p, []byte(b.String()), 0o644)
	}
	show, _ := strconv.Atoi(os.Getenv("ZZ_SHOW"))
	total := 0
	for _, k := range []string{"1 height 50%", "2 span rows", "3 percent row", "4 percent column", "5 span columns", "6 none"} {
		l := by[k]
		sort.Slice(l, func(i, j int) bool { return len(how[l[i]]) < len(how[l[j]]) })
		total += len(l)
		t.Logf("== %s: %d", k, len(l))
		for _, g := range l[:min(show, len(l))] {
			t.Logf("#%d %s\n   %s", g, how[g], strings.Join(off[g][:min(12, len(off[g]))], "\n   "))
		}
	}
	t.Logf("TOTAL %d of %d, stray %d", total, n, stray)
}
