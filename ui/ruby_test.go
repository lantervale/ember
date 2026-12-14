package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestRubyElementsTakeChromesDefaultStyle(t *testing.T) {
	d := ui.NewDocument(ui.CSS(`body { font-size: 20px; }`))
	rt, rp, rtc := ui.Rt(ui.Text("an")), ui.Rp(ui.Text("(")), ui.Rtc(ui.Rt(ui.Text("in")))
	ruby := ui.Ruby(ui.Rb(ui.Text("base")), rp, rt, rtc)
	d.Body().Append(ruby)
	d.Layout(geom.V2(300, 200))
	for _, c := range []struct {
		n          *ui.Node
		name, want string
	}{
		{ruby, "display", "ruby"},
		{rt, "display", "ruby-text"},
		{rt, "font-size", "10px"},
		{rtc, "display", "ruby-text"},
		{rtc.Children()[0], "font-size", "10px"},
		{rp, "display", "none"},
		{ruby, "ruby-position", "over"},
	} {
		got, ok := d.ComputedValue(c.n, c.name)
		require.True(t, ok)
		assert.Equal(t, c.want, got, "%s of %s", c.name, c.n.Tag())
	}
	_, shown := d.BoxOf(rp)
	assert.False(t, shown, "an rp is hidden")
}

func TestALineBreaksBeforeARubyOrBetweenItsColumnsNeverInsideOne(t *testing.T) {
	d := ui.NewDocument(ui.CSS(`div { width: 60px; font-size: 20px; } rt { font-size: 50%; }`))
	var rubies []*ui.Node
	kids := []ui.Arg{}
	for i, base := range []string{"aaaa", "bbbb"} {
		r := ui.Ruby(ui.Text(base), ui.Rt(ui.Text("x")))
		rubies = append(rubies, r)
		if i > 0 {
			kids = append(kids, ui.Text(" "))
		}
		kids = append(kids, r)
	}
	pairs := ui.Ruby(ui.Text("ccc"), ui.Rt(ui.Text("1")), ui.Text("ddd"), ui.Rt(ui.Text("2")))
	d.Body().Append(ui.Div(kids...), ui.Div(pairs))
	d.Layout(geom.V2(300, 300))

	first, _ := d.BoxOf(rubies[0])
	second, _ := d.BoxOf(rubies[1])
	assert.Greater(t, second.Y, first.Y, "the second ruby goes to the next line")
	assert.InDelta(t, first.H, second.H, 0.01, "its box with its column, none of it left on the line before")
	both, _ := d.BoxOf(pairs)
	assert.Greater(t, both.H, first.H+1, "two columns too wide for a line break between them")
}
