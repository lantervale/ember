// 11 Switch: kit.Switch off and on in every state, on ember's
// window colour.
package main

import (
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

const sheet = `
body { background-color: var(--window-color); padding: 16px; display: grid;
  grid-template-columns: max-content repeat(2, max-content); gap: 12px 24px; align-items: center; }
`

func main() {
	d := usual.Document(kit.Theme(), css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(sheet)}}, "page.css"))
	d.Body().Append(kit.Label(""), kit.Label("off", ui.Class("kit-caps")), kit.Label("on", ui.Class("kit-caps")))
	for _, s := range []struct {
		name  string
		state dom.State
	}{
		{"default", 0},
		{"hover", dom.Hover},
		{"focus-visible", dom.Focus | dom.FocusVisible},
		{"disabled", dom.Disabled},
	} {
		d.Body().Append(kit.Label(s.name, ui.Class("kit-form-label")))
		for _, on := range []bool{false, true} {
			args := []ui.Arg{ui.Checked(on)}
			if s.state == dom.Disabled {
				args = append(args, ui.Disabled())
			}
			c := kit.Switch("Music", args...)
			d.Body().Append(c)
			switch s.state {
			case dom.Hover:
				pages.Pin(d, c, dom.Hover)
			case dom.Focus | dom.FocusVisible:
				pages.Pin(d, kit.SwitchTrack(c), s.state)
			// States this page pins on the switch itself.
			case dom.Focus, dom.FocusVisible, dom.Active, dom.Disabled, dom.Checked, dom.Open, dom.Modal, dom.FocusWithin,
				dom.Target, dom.Empty, dom.Indeterminate, dom.PlaceholderShown, dom.Default, dom.Valid, dom.Invalid,
				dom.UserValid, dom.UserInvalid, dom.InRange, dom.OutOfRange, dom.PopoverOpen, dom.ContainerHover,
				dom.TrackHover, dom.ThumbHover, dom.ContainerActive, dom.TrackActive, dom.ThumbActive, dom.PartHover,
				dom.PartActive, dom.Defined:
			}
		}
	}
	pages.Run(d, 360, 200)
}
