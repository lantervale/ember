package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func withClass(t *testing.T, root *ui.Node, class string) *ui.Node {
	t.Helper()
	var found *ui.Node
	root.Walk(func(n *ui.Node) bool {
		if found == nil && n.HasClass(class) {
			found = n
		}

		return found == nil
	})
	require.NotNil(t, found, class)

	return found
}

func TestThePlainestRuleOfAProgramChangesAFileDialog(t *testing.T) {
	mine := style.Sheet("mine",
		style.Rule(selector.Any(),
			style.FontSize(style.Px(21)),
			style.MinWidth(style.Px(7)),
		),
	)
	d := usual.Document(kit.Theme(), ui.Styles(mine))
	fd := kit.NewFileDialog(d, assets())
	fd.Open("pictures")
	d.Layout(geom.V2(960, 640))

	for class, property := range map[string]string{
		"kit-file-dialog": "font-size",
		"kit-file-ok":     "min-width",
		"kit-file-pane":   "min-width",
		"kit-file-list":   "font-size",
		"kit-file-hint":   "font-size",
		"kit-file-search": "font-size",
	} {
		t.Run(class, func(t *testing.T) {
			want := map[string]string{"font-size": "21px", "min-width": "7px"}[property]

			value, _ := css.ComputedValue(d, withClass(t, fd.Node(), class), property)

			assert.Equal(t, want, value)
		})
	}
}

func TestWhatAFileDialogHidesTakesNoRoom(t *testing.T) {
	s, fd := dialog(t)
	fd.Open("pictures")
	s.frames(2)

	for _, class := range []string{"kit-file-type", "kit-file-label", "kit-file-info", "kit-file-note", "kit-thumbnails"} {
		t.Run(class, func(t *testing.T) {
			n := withClass(t, fd.Node(), class)
			require.True(t, hasAttr(n, "hidden"))

			assert.Equal(t, "none", computed(s, n, "display"))
		})
	}
}
