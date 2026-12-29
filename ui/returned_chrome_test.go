//go:build chrome

package ui_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/uichrome"
)

const returningInChrome = `<!DOCTYPE html><style>%s</style>
	<body><script>
		const page = ` + "`" + `<div id=list><div id=card><span id=label>Words</span></div><p id=last></p></div>
			<div id=other></div>` + "`" + `;
		let list, other, card, label, last;
		const color = (n) => getComputedStyle(n).color;
		const read = () => color(last);
		const blue = (...nodes) => nodes.forEach((n) => n.classList.add("blue"));
		const moving = (n) => color(n) !== "rgb(0, 0, 255)";
		const begin = () => {
			document.body.innerHTML = page;
			[list, other, card, label, last] = ["list", "other", "card", "label", "last"]
				.map((id) => document.getElementById(id));
			color(card);
			color(label);
		};
	</script>`

func chromesReturning(t *testing.T) *uichrome.Session {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, returningInChrome, returningSheet)
	}))
	t.Cleanup(srv.Close)

	return uichrome.Open(t, srv.URL, geom.V2(400, 300), 1)
}

func TestChromeMovesAnElementPutInAgainFromNothing(t *testing.T) {
	s := chromesReturning(t)
	for _, c := range returns() {
		t.Run(c.name, func(t *testing.T) {
			var got []bool

			s.Eval(`(() => { begin(); `+c.script+`; return [moving(card), moving(label)]; })()`, &got)

			assert.Equal(t, []bool{c.card, c.label}, got)
		})
	}
}

func TestChromeStartsAnAnimationAnewOnAnElementPutInAgain(t *testing.T) {
	s := chromesReturning(t)
	for script, anew := range map[string]bool{
		`list.append(card)`:           true,
		`other.append(list)`:          true,
		`list.moveBefore(card, null)`: false,
		`list.append(last)`:           false,
	} {
		t.Run(script, func(t *testing.T) {
			var got bool

			s.Eval(`(() => {
				begin();
				label.classList.add("fades");
				label.getAnimations()[0].currentTime = 5000;
				`+script+`;
				return Number(getComputedStyle(label).opacity) < 0.1;
			})()`, &got)

			assert.Equal(t, anew, got)
		})
	}
}
