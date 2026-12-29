package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestASheetAsksForAttributesOfNoNamespace has attributes of one name in several namespaces, or in
// none: a selector and attr() read the one of none alone, as in a browser (WPT
// css-values/attr-null-namespace).
func TestASheetAsksForAttributesOfNoNamespace(t *testing.T) {
	const one, two = "urn:one", "urn:two"
	for _, c := range []struct {
		name  string
		write func(n *ui.Node)
		want  string
		reads string
	}{
		{"none", func(*ui.Node) {}, "400", "fallback"},
		{"of a namespace", func(n *ui.Node) { dom.SetAttrNS(n, one, "kind", "a") }, "400", "fallback"},
		{"of a namespace, with its prefix", func(n *ui.Node) { dom.SetAttrNS(n, one, "o:kind", "a") }, "400", "fallback"},
		{"of no namespace", func(n *ui.Node) { n.SetAttr("kind", "b") }, "800", "b"},
		{"of two, then of none", func(n *ui.Node) {
			dom.SetAttrNS(n, one, "kind", "a")
			dom.SetAttrNS(n, two, "t:kind", "a")
			dom.SetAttrNS(n, "", "kind", "b")
		}, "800", "b"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := usual.Document(css.CSS(`
				p { --read: attr(kind type(*), fallback); }
				[kind] { font-weight: 800; }
			`))
			p := html.P()
			d.Body().Append(p)
			d.Layout(geom.V2(200, 100))

			c.write(p)
			d.Layout(geom.V2(200, 100))

			weight, _ := css.ComputedValue(d, p, "font-weight")
			read, _ := css.ComputedValue(d, p, "--read")
			assert.Equal(t, c.want, weight)
			assert.Equal(t, c.reads, read)
		})
	}
}
