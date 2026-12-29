//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func hitID(d *ui.Document, p geom.Vec2) string {
	if n := ui.HitAt(d, p); n != nil {
		return n.ID()
	}

	return ""
}

// TestPointsBetweenPixelsHitAsInChrome finds what lies under points a quarter of a pixel apart, in
// boxes that cut what they hold, as they stand and turned, shrunk far down or grown.
func TestPointsBetweenPixelsHitAsInChrome(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		#round { position: absolute; top: 20px; left: 20px; width: 60px; height: 60px; }
		.cuts { overflow: hidden; margin: 7px 0 0 9.5px; width: 40px; height: 21.25px; }
		.held { margin: 5px; width: 60px; height: 9px; }
	`
	size := geom.V2(120, 120)
	var points []geom.Vec2
	var asked [][2]float32
	for y := float32(10); y < 110; y += 0.75 {
		for x := float32(10); x < 110; x += 0.75 {
			points = append(points, geom.V2(x, y))
			asked = append(asked, [2]float32{x, y})
		}
	}
	js, err := json.Marshal(asked)
	require.NoError(t, err)

	for _, transform := range []string{"none", "translate(0.5px, 0.25px)", "scale(0.1)", "scale(0.5)", "scale(1.37)"} {
		t.Run(transform, func(t *testing.T) {
			round := html.Div(ui.ID("round"), css.Style("transform: "+transform))
			for i := range 2 {
				held := html.Div(ui.ID(fmt.Sprint("held", i)), ui.Class("held"))
				round.Append(html.Div(ui.ID(fmt.Sprint("cuts", i)), ui.Class("cuts"), held))
			}
			d := usual.Document(css.CSS(sheet))
			d.Body().Append(round)
			d.Layout(size)

			out, wrong := uichrome.Eval(d, size, `return `+string(js)+`.map(([x, y]) => {
				const e = document.elementFromPoint(x, y);
				return e ? e.id : "";
			});`)
			require.NoError(t, wrong)
			var want []string
			require.NoError(t, json.Unmarshal(out, &want))
			require.Len(t, want, len(points))

			seen := map[string]bool{}
			for i, p := range points {
				seen[want[i]] = true
				require.Equal(t, want[i], hitID(d, p), "at %v", p)
			}
			assert.True(t, seen["held0"] && seen["cuts1"], "the points reach what is in the box")
		})
	}
}

// TestTheMouseBetweenPixelsHitsAsInChrome moves Chrome's own mouse past the edges of a box that
// starts on a pixel and of some that do not.
func TestTheMouseBetweenPixelsHitsAsInChrome(t *testing.T) {
	const sheet = "body { margin: 0; } #box { position: absolute; top: 10px; width: 30px; height: 50px; }"
	page := "<!doctype html><style>" + sheet + "</style><div id=box></div>"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, page)
	}))
	defer server.Close()
	size := geom.V2(400, 300)
	chrome := uichrome.Open(t, server.URL, size, 1)

	for _, left := range []float32{20, 20.25, 20.5, 20.75} {
		style := fmt.Sprintf("left: %gpx", left)
		var ready bool
		chrome.Eval(`(() => {
			document.getElementById("box").style.cssText = "`+style+`";
			addEventListener("mousemove", (event) => { window.under = event.target.id; });
			return true;
		})()`, &ready)
		d := usual.Document(css.CSS(sheet))
		d.Body().Append(html.Div(ui.ID("box"), css.Style(style)))
		d.Layout(size)

		for _, x := range []float32{19, 19.25, 19.5, 19.75, 20, 20.5, 21, 50, 50.25, 50.5, 50.75, 51} {
			chrome.Move(x, 30, 0, false)
			var want string
			chrome.Eval("window.under", &want)

			assert.Equal(t, want, hitID(d, geom.V2(x, 30)), "a box from %v, the mouse at %v", left, x)
		}
	}
}
