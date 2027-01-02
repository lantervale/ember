//go:build chrome

package layout_test

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"os"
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

type roomRecorder struct {
	testing.TB
	lines []string
}

func (r *roomRecorder) Errorf(f string, a ...any) { r.lines = append(r.lines, fmt.Sprintf(f, a...)) }

func TestRandomRooms(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 1))
	pick := func(l ...string) string { return l[r.IntN(len(l))] }
	d := usual.Document(css.CSS(`
		body { margin: 0; font-size: 0; line-height: 0; }
		.room { display: flow-root; margin-left: 200px; height: 200px; width: 100px; }
		i { display: inline-block; width: 7px; height: 9px; }
		u { display: block; height: 11px; }
	`))
	const n = 3000
	how := make([]string, n)
	for g := range n {
		room := html.Div(ui.Class("room"))
		for range 2 + r.IntN(4) {
			st := "float: " + pick("left", "left", "right") + "; width: " + pick("0", "0", "10px", "10px", "30px", "90px", "100px", "120px") +
				"; height: " + pick("0", "12px", "20px", "40px", "60px") + pick("", "", "", "; margin-left: -10px", "; margin-right: -20px", "; clear: left")
			how[g] += "[" + st + "] "
			room.Append(html.B(css.Style(st)))
			if r.IntN(4) == 0 {
				how[g] += "block "
				room.Append(html.U())
			}
		}
		box := "overflow: hidden; height: " + pick("0", "9px", "9px", "30px") + pick("", "", "; width: 20px", "; width: 0", "; width: 50%", "; width: 100%",
			"; padding: 0 3px", "; border-left: 2px solid", "; min-width: 5px", "; margin-left: 10px", "; margin-right: 10px", "; margin: 4px", "; clear: left",
			"; max-width: 15px", "; margin: 0 auto; width: 20px", "; margin-left: 130px", "; margin-top: -8px", "; margin-top: -15px", "; margin-top: -8px", "; margin: 0 -10px", "; margin: -8px -10px 0") + pick("", "", "", "; display: table", "; display: flex", "; display: grid", "; direction: rtl")
		how[g] += "BOX[" + box + "] "
		inner := pick("", "", "margin-left: 30px", "margin-left: 90px", "margin-right: 30px")
		if inner != "" {
			how[g] += "IN[" + inner + "] "
		}
		if r.IntN(3) == 0 {
			lift := pick("margin-top: -5px", "margin-top: -14px")
			how[g] += "LINES[" + lift + "] "
			room.Append(html.Div(css.Style(lift), html.I(), html.I(), html.I()))
		}
		room.Append(html.Div(css.Style(inner), html.Div(css.Style(box), html.I())))
		for range r.IntN(9) {
			how[g] += "i "
			room.Append(html.I())
		}
		d.Body().Append(room)
	}
	rec := &roomRecorder{TB: t}
	uichrome.Match(rec, d, geom.V2(1200, 800))
	re := regexp.MustCompile(`^html > body:0 > div:(\d+)\b`)
	var out strings.Builder
	seen := map[int]bool{}
	for _, l := range rec.lines {
		m := re.FindStringSubmatch(l)
		if m == nil {
			t.Log("stray", l)
			continue
		}
		g, _ := strconv.Atoi(m[1])
		if !seen[g] {
			seen[g] = true
			fmt.Fprintf(&out, "%d\t%s\t%s\n", g, how[g], strings.TrimPrefix(l, "html > body:0 > "))
		}
	}
	os.WriteFile(os.Getenv("ZZ_OUT"), []byte(out.String()), 0o644)
	t.Logf("%d of %d", len(seen), n)
}
