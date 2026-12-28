package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramAlwaysChangesAnIconOrAPicture(t *testing.T) {
	set := testIcons(t)
	pictures := map[string]struct {
		build    func(args ...ui.Arg) *ui.Node
		set      style.Setting
		property string
		want     string
	}{
		"an icon": {
			func(args ...ui.Arg) *ui.Node { return kit.NewIcon(set, "square", args...) },
			style.FontWeight(style.WeightBold), "font-weight", "700",
		},
		"an image that keeps its aspect": {
			func(args ...ui.Arg) *ui.Node { return kit.Image("x.png", append(args, kit.KeepAspect())...) },
			style.ObjectFit(style.FitCover), "object-fit", "cover",
		},
		"a tiled image": {
			func(args ...ui.Arg) *ui.Node { return kit.TileImage("x.png", args...) },
			style.BackgroundRepeat(style.NoRepeat), "background-repeat", "no-repeat",
		},
		"a colour box": {
			func(args ...ui.Arg) *ui.Node { return kit.ColorRect(style.RGB(255, 0, 0), args...) },
			style.MinWidth(style.Px(30)), "min-width", "30px",
		},
	}
	for picture, p := range pictures {
		rule := func(by selector.Subject) []ui.DocumentOption {
			return []ui.DocumentOption{ui.Styles(style.Sheet("mine", style.Rule(by, p.set)))}
		}
		for name, c := range map[string]struct {
			args    []ui.Arg
			options []ui.DocumentOption
		}{
			"by a class":            {args: []ui.Arg{ui.Class("mine")}, options: rule(selector.Class("mine"))},
			"by the plainest rule":  {options: rule(selector.Any())},
			"by a style of its own": {args: []ui.Arg{ui.Styled(p.set)}},
		} {
			t.Run(picture+" "+name, func(t *testing.T) {
				made := p.build(c.args...)
				d := usual.Document(append([]ui.DocumentOption{kit.Theme()}, c.options...)...)
				d.Body().Append(made)
				d.Layout(geom.V2(300, 300))

				value, _ := css.ComputedValue(d, made, p.property)

				assert.Equal(t, p.want, value)
			})
		}
	}
}

func TestAnIconIsUprightAndRegularInAnyText(t *testing.T) {
	set := testIcons(t)
	label := kit.Label("Save", kit.Icon(set, "square"), ui.Class("kit-bold", "kit-italic"))
	icon := label.Children()[0]
	s := show(t, label)

	assert.Equal(t, "700", computed(s, label, "font-weight"))
	assert.Equal(t, "normal", computed(s, icon, "font-style"))
	assert.NotEqual(t, "700", computed(s, icon, "font-weight"))
	assert.NotEqual(t, "0px", computed(s, icon, "margin-right"), "apart from the text")
}
