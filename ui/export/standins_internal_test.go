package export

import (
	"testing"

	"github.com/stretchr/testify/assert"

	embercss "github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

func TestAnElementGivenABehaviourIsWrittenUnderTheTagThatHasIt(t *testing.T) {
	tests := map[string]struct {
		built *ui.Node
		want  string
	}{
		"a line of text": {
			built: ui.Element("x-field", ui.EditLine(), ui.Value("Heron")),
			want:  `<input data-ember-name="x-field" value="Heron">`,
		},
		"a line of a type": {
			built: ui.Element("x-field", ui.EditLine(), ui.Type("number"), ui.Value("3")),
			want:  `<input data-ember-name="x-field" type="number" value="3">`,
		},
		"text of several lines": {
			built: ui.Element("x-area", ui.EditText(), ui.Text("Once")),
			want:  `<textarea data-ember-name="x-area">Once</textarea>`,
		},
		"a check": {
			built: ui.Element("x-check", ui.Check(), ui.Checked(true)),
			want:  `<input data-ember-name="x-check" type="checkbox" checked="">`,
		},
		"a range": {
			built: ui.Element("x-range", ui.Range(), ui.Value("40")),
			want:  `<input data-ember-name="x-range" type="range" value="40">`,
		},
		"a choice and its options": {
			built: ui.Element("x-pick", ui.Choose(),
				ui.Element("x-offer", ui.Option(), ui.Text("Bow")),
				ui.Element("x-offer", ui.Option(), ui.Selected(), ui.Text("Wand")),
			),
			want: `<select data-ember-name="x-pick"><option data-ember-name="x-offer">Bow</option>` +
				`<option data-ember-name="x-offer" selected="">Wand</option></select>`,
		},
		"a choice with its text in the middle": {
			built: ui.Element("x-pick", ui.Choose(), ui.Styled(style.AlignContent(style.AlignCenter))),
			want:  `<select style="align-content: center; align-items: center" data-ember-name="x-pick"></select>`,
		},
		"a disclosure": {
			built: ui.Element("x-fold", ui.Disclose(), ui.Element("x-bar", ui.Discloser())),
			want:  `<details data-ember-name="x-fold"><summary data-ember-name="x-bar"></summary></details>`,
		},
		"a label": {
			built: ui.Element("x-label", ui.Labels(), ui.For("name")),
			want:  `<label data-ember-name="x-label" for="name"></label>`,
		},
		"a closed modal": {
			built: ui.Element("x-panel", ui.Modal()),
			want:  `<dialog data-ember-closed="" data-ember-name="x-panel"></dialog>`,
		},
		"a progress": {
			built: ui.Element("x-bar", ui.ShowProgress(), ui.Value("0.5")),
			want:  `<progress data-ember-name="x-bar" value="0.5"></progress>`,
		},
		"a picture": {
			built: ui.Element("x-frame", ui.ShowPicture(), ui.Attr("alt", "A bow")),
			want:  `<img data-ember-name="x-frame" alt="A bow">`,
		},
		"a tag of HTML's given another": {
			built: html.Div(ui.Press()),
			want:  `<div tabindex="0"></div>`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			d.Body().Append(tt.built)
			d.Layout(geom.V2(200, 100))

			assert.Contains(t, written(t, d), tt.want)
		})
	}
}

func TestANeutralTableIsWrittenAsOneForItsSpans(t *testing.T) {
	part := func(name string, display style.DisplayKind, args ...ui.Arg) *ui.Node {
		shown := ui.Styled(style.Display(display))

		return ui.Element(name, append([]ui.Arg{shown}, args...)...)
	}
	cell := part("x-cell", style.DisplayTableCell, ui.Attr("colspan", "2"))
	row := part("x-row", style.DisplayTableRow, cell)
	loose := part("x-table", style.DisplayTable, part("x-row", style.DisplayTableRow))
	d := usual.Document()
	d.Body().Append(
		part("x-table", style.DisplayTable, part("x-rows", style.DisplayTableRowGroup, row)),
		loose,
	)
	d.Layout(geom.V2(200, 100))

	page := written(t, d)

	assert.Contains(t, page, `<table style="display: table" data-ember-name="x-table"><tbody `)
	assert.Contains(t, page, `<tr style="display: table-row" data-ember-name="x-row"><td `)
	assert.Contains(t, page, `<x-table style="display: table"><x-row `, "a parser would move a row out of its table")
}

func TestARuleFollowsTheNameOfWhatItNames(t *testing.T) {
	names := map[string][]string{
		"x-field": {"input"},
		"x-many":  {"input", "select"},
	}
	tests := map[string]struct{ css, want string }{
		"a stand-in's name": {
			css:  "x-field:hover { color: red; }",
			want: `:is(input):where([data-ember-name="x-field"]):hover { color: red; }`,
		},
		"a name written two ways": {
			css:  "p > x-many { color: red; }",
			want: `p > :is(input, select):where([data-ember-name="x-many"]) { color: red; }`,
		},
		"the tag it stands in for": {
			css:  "div, input { color: red; }",
			want: `div, input:where(:not([data-ember-name])) { color: red; }`,
		},
		"inside a function": {
			css:  ":where(input, x-field) { color: red; }",
			want: `:where(input:where(:not([data-ember-name])), :is(input):where([data-ember-name="x-field"])) { color: red; }`,
		},
		"classes, ids and values": {
			css:  `.input#input[title="a input"] { grid-area: input; }`,
			want: `.input#input[title="a input"] { grid-area: input; }`,
		},
		"inside a media query": {
			css:  "@media (width > 10px) { input { color: red; } }",
			want: "@media (width > 10px) { input:where(:not([data-ember-name])) { color: red; } }",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, renamed(tt.css, names))
		})
	}
}

func TestAPageWithoutStandInsIsWrittenAsBefore(t *testing.T) {
	d := usual.Document(embercss.CSS("input { color: red; }"))
	d.Body().Append(html.Input())
	d.Layout(geom.V2(200, 100))

	page := written(t, d)

	assert.Contains(t, page, "\ninput { color: red; }")
	assert.NotContains(t, page, nameMark)
}

func TestAModalShownAsAPopoverIsNotWrittenClosed(t *testing.T) {
	d := usual.Document()
	panel := ui.Element("x-panel", ui.Modal(), ui.Attr("popover", ""))
	d.Body().Append(panel)
	d.ShowPopover(panel, nil)
	d.Layout(geom.V2(200, 100))

	assert.NotContains(t, written(t, d), closedAttribute+`=""`)
}
