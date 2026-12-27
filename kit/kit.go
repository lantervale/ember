// Package kit is ember's components on ui: each is an element with a
// class, or a small composite where HTML has none, styled by the shared
// sheet Theme gives a Document. A component lives in its own file here, its
// rules beside it (button.go, button_look.go).
package kit

import (
	"embed"
	"sync"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

//go:embed images/*.png
var pictures embed.FS

// Theme is ember's look for a Document: the palette as CSS variables
// named as the old ember/ui's theme names them, then each component's rules.
func Theme() ui.DocumentOption {
	files := ui.Images(pictures)
	base := ui.Defaults(elements())
	rules := ui.Styles(theme())

	return func(d *ui.Document) {
		files(d)
		base(d)
		rules(d)
	}
}

// componentLook is the rules of one component, under its name.
type componentLook struct {
	name  string
	rules []rule
}

// looks are kit's rules, component by component. Their order counts: of two
// rules of one weight, the later wins.
func looks() []componentLook {
	return []componentLook{
		{"00-base", baseLook()},
		{"01-label", labelLook()},
		{"03-icons", iconLook()},
		{"04-image", imageLook()},
		{"05-separator", separatorLook()},
		{"06-row-column", rowColumnLook()},
		{"07-grid", gridLook()},
		{"08-panel", panelLook()},
		{"10-check", checkLook()},
		{"11-switch", switchLook()},
		{"12-slider", sliderLook()},
		{"13-progress", progressLook()},
		{"14-textinput", textInputLook()},
		{"14b-shortcodes", shortcodesLook()},
		{"15-textarea", textAreaLook()},
		{"16-number-field", numberFieldLook()},
		{"17-choice", choiceLook()},
		{"18-popup", popUpLook()},
		{"19-path-pop-up", pathPopUpLook()},
		{"20-tooltip", tooltipLook()},
		{"21-scroll", scrollLook()},
		{"22-form", formLook()},
		{"23-tabs", tabsLook()},
		{"24-table", tableLook()},
		{"25-sidebar", sidebarLook()},
		{"26-thumbnails", thumbnailsLook()},
		{"27-status-bar", statusBarLook()},
		{"28-menu", menuLook()},
		{"29-menu-bar", menuBarLook()},
		{"30-window", windowLook()},
		{"31-alert", alertLook()},
		{"32-file-dialog", fileDialogLook()},
		{"33-hint", hintLook()},
	}
}

// elements is what the kit's own elements are, under the style each control is given.
//
//nolint:gochecknoglobals // made once, shared by every Document that takes it
var elements = sync.OnceValue(func() style.Stylesheet {
	var rulesets []style.Ruleset
	for _, r := range elementsLook() {
		rulesets = append(rulesets, r.ruleset())
	}

	return style.Sheet("kit-elements", rulesets...)
})

// theme is kit's rules as one sheet, component after component.
//
//nolint:gochecknoglobals // made once, shared by every Document that takes it
var theme = sync.OnceValue(func() style.Stylesheet {
	var rulesets []style.Ruleset
	for _, component := range looks() {
		for _, r := range component.rules {
			rulesets = append(rulesets, r.ruleset())
		}
	}

	return style.Sheet("kit", rulesets...)
})
