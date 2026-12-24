// Package kit is ember's components on ui: each is an element with a
// class, or a small composite where HTML has none, styled by the shared
// sheet Theme gives a Document. A component lives in its own file here, its
// rules beside it (button.go, button_look.go).
package kit

import (
	"embed"
	"io/fs"
	"path"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

//go:embed images/*.png
var pictures embed.FS

// Theme is ember's look for a Document: the palette as CSS variables
// named as the old ember/ui's theme names them, then each component's rules.
func Theme() ui.DocumentOption {
	return css.Stylesheet(themeFS(), "ember.css")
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
		{"09-button", buttonLook()},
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

// lookText is look, written once for every Document that takes Theme.
//
//nolint:gochecknoglobals // made once, never changed
var lookText = sync.OnceValue(look)

// look is kit's rules as one CSS text.
func look() string {
	var b strings.Builder
	for _, component := range looks() {
		b.WriteString("/* " + component.name + " */\n")
		b.WriteString(textOf(component.rules))
		b.WriteString("\n")
	}

	return b.String()
}

// themeFS is one sheet, ember.css, holding kit's look, and the pictures it
// names, under images/.
func themeFS() fs.FS {
	files := fstest.MapFS{"ember.css": {Data: []byte(lookText())}}
	entries, err := fs.ReadDir(pictures, "images")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		name := path.Join("images", e.Name())
		var data []byte
		data, err = fs.ReadFile(pictures, name)
		if err != nil {
			panic(err)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	return files
}
