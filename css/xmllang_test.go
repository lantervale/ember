package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

const xmlSpace = "http://www.w3.org/XML/1998/namespace"

func TestTheLangOfXMLsNamespaceIsAnElementsLanguage(t *testing.T) {
	d := usual.Document(css.CSS(`p { width: 10px } p:lang(fr) { width: 20px } p:lang(de) { width: 30px }`))
	inside := html.P()
	n := html.Div(inside)
	d.Body().Append(n)

	for _, c := range []struct {
		name   string
		change func()
		want   float32
	}{
		{"none", func() {}, 10},
		{"xml:lang", func() { dom.SetAttrNS(n, xmlSpace, "xml:lang", "fr") }, 20},
		{"another", func() { dom.SetAttrNS(n, xmlSpace, "xml:lang", "de") }, 30},
		{"it wins over lang", func() { n.SetAttr("lang", "fr") }, 30},
		{"taken away, lang is left", func() { dom.RemoveAttrNS(n, xmlSpace, "lang") }, 20},
		{"under another prefix", func() { dom.SetAttrNS(n, xmlSpace, "x:lang", "de") }, 30},
		{"both gone", func() { dom.RemoveAttrNS(n, xmlSpace, "lang"); n.RemoveAttr("lang") }, 10},
		{"written so in a page of HTML", func() { n.SetAttr("xml:lang", "fr") }, 10},
		{"a lang of another namespace", func() { dom.SetAttrNS(n, "urn:x", "x:lang", "fr") }, 10},
	} {
		c.change()
		d.Layout(geom.V2(300, 200))

		assert.InDelta(t, c.want, d.BorderBox(inside).W, 0.01, c.name)
	}
}
