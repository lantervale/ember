package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// The functions in the value of an attribute attr() reads by a type are replaced
// where the attr() stands. An attribute in a cycle is invalid, so the attr() that
// asked from outside it takes its fallback. The cases are those of WPT's
// css-values/attr-cycle.html and css-mixins/functions/local-attr-substitution.html.
func TestAttrReplacesTheFunctionsOfTheAttributesValue(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name       string
		sheet      string
		attributes map[string]string
		want       string
	}{
		{
			name:       "a variable of the element",
			sheet:      `#target { --v: 7px; --actual: attr(data-foo type(*)); }`,
			attributes: map[string]string{"data-foo": "calc(var(--v) + 1px)"},
			want:       "calc(7px + 1px)",
		},
		{
			name:       "a variable that comes to the type",
			sheet:      `#target { --v: 7px; --actual: attr(data-foo type(<length>)); }`,
			attributes: map[string]string{"data-foo": "var(--v)"},
			want:       "7px",
		},
		{
			name:       "a variable that comes to another type",
			sheet:      `#target { --v: red; --actual: attr(data-foo type(<length>), 3px); }`,
			attributes: map[string]string{"data-foo": "var(--v)"},
			want:       "3px",
		},
		{
			name:       "another attribute",
			sheet:      `#target { --actual: attr(data-foo type(*)); }`,
			attributes: map[string]string{"data-foo": "attr(data-bar type(<length>), 3px)", "data-bar": "5px"},
			want:       "5px",
		},
		{
			name:       "a string keeps its functions",
			sheet:      `#target { --v: 7px; --actual: attr(data-foo); }`,
			attributes: map[string]string{"data-foo": "var(--v)"},
			want:       `"var(--v)"`,
		},
		{
			name:       "a local of the function that reads it",
			sheet:      `@function --f() { --x: PASS; result: attr(data-foo type(*)); } #target { --x: FAIL; --actual: --f(); }`,
			attributes: map[string]string{"data-foo": "var(--x)"},
			want:       "PASS",
		},
		{
			name:       "a parameter of the function that reads it",
			sheet:      `@function --f(--x) { result: attr(data-foo type(*)); } #target { --x: FAIL; --actual: --f(PASS); }`,
			attributes: map[string]string{"data-foo": "var(--x)"},
			want:       "PASS",
		},
		{
			name: "a cycle through a fallback no one takes",
			sheet: `
@function --f() {
	--valid: PASS;
	--x: var(--valid, attr(data-foo type(*)));
	--y: attr(data-foo type(*), FAIL);
	result: var(--y, FAIL);
}
#target { --actual: --f(); }`,
			attributes: map[string]string{"data-foo": "var(--x)"},
			want:       "PASS",
		},
		{
			name:       "an attribute that reads itself",
			sheet:      `#target { --actual: attr(data-foo type(<length>), 11px); }`,
			attributes: map[string]string{"data-foo": "attr(data-foo type(<length>), 3px)"},
			want:       "11px",
		},
		{
			name:  "three attributes in a cycle",
			sheet: `#target { --actual: attr(data-foo type(*), 1px); }`,
			attributes: map[string]string{
				"data-foo": "attr(data-bar type(*), 2px)",
				"data-bar": "attr(data-baz type(*), 3px)",
				"data-baz": "attr(data-foo type(*), 4px)",
			},
			want: "1px",
		},
		{
			name:       "a property its attribute reads",
			sheet:      `#target { --x: attr(data-foo type(<length>), 3px); --actual: var(--x, none); }`,
			attributes: map[string]string{"data-foo": "var(--x, 11px)"},
			want:       "none",
		},
		{
			name:       "a property and an attribute, the attribute asked first",
			sheet:      `#target { --actual: attr(data-foo type(*), none) var(--x, none); --x: attr(data-foo type(*), 5px); }`,
			attributes: map[string]string{"data-foo": "var(--x, 6px)"},
			want:       "none none",
		},
		{
			name:       "an attribute that reads itself as a string",
			sheet:      `#target { --actual: attr(data-foo type(*), abc); }`,
			attributes: map[string]string{"data-foo": "attr(data-foo)"},
			want:       "abc",
		},
		{
			name:  "an attribute read as a string by the one it reads",
			sheet: `#target { --actual: attr(data-foo type(*), abc); }`,
			attributes: map[string]string{
				"data-foo": "attr(data-bar type(*), fallback)",
				"data-bar": "attr(data-foo) attr(data-bar)",
			},
			want: "abc",
		},
		{
			name:  "a string of an attribute, through a property, is no cycle",
			sheet: `#target { --x: attr(data-foo); --actual: attr(data-foo type(*)); }`,
			attributes: map[string]string{
				"data-foo": "attr(data-bar, 11) var(--x, 3)",
				"data-bar": "var(--x)",
			},
			want: `"var(--x)" "attr(data-bar, 11) var(--x, 3)"`,
		},
		{
			name:       "a string of an attribute, through a local, is no cycle",
			sheet:      `@function --f() { --x: attr(data-foo); result: attr(data-foo type(*)); } #target { --actual: --f(); }`,
			attributes: map[string]string{"data-foo": "var(--x)"},
			want:       `"var(--x)"`,
		},
		{
			name:       "a cycle in a fallback no one takes",
			sheet:      `#target { --actual: attr(data-foo type(*), var(--actual)); }`,
			attributes: map[string]string{"data-foo": "3"},
			want:       "3",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			target := with(el(dom.Div, "target"), dom.NewText("one"))
			for name, value := range c.attributes {
				target.SetAttr(name, value)
			}
			root := page(target)

			NewTransitions().Compute(root, []*Sheet{sheet(t, c.sheet)})

			assert.Equal(t, c.want, customTextOf(styleOf(target), "--actual"))
		})
	}
}

// A change of an attribute that another one names reaches the element.
func TestAnAttributeReadThroughAnotherRestylesTheElement(t *testing.T) {
	t.Parallel()

	target := with(el(dom.Div, "target"), dom.NewText("one"))
	target.SetAttr("data-foo", "attr(data-bar type(<length>), 3px)")
	target.SetAttr("data-bar", "5px")
	root := page(target)
	sheets := []*Sheet{sheet(t, `#target { width: attr(data-foo type(<length>)); }`)}
	tr := NewTransitions()
	width := func() string {
		tr.Compute(root, sheets)
		value, _ := inspect(tr.Element(target)).ComputedValue("width")

		return value
	}
	assert.Equal(t, "5px", width())

	target.SetAttr("data-bar", "8px")
	assert.Equal(t, "8px", width())

	target.RemoveAttr("data-bar")
	assert.Equal(t, "3px", width())
}
