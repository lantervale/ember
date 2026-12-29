package main

import (
	"slices"

	"github.com/lantervale/ember/tools/rewrite/internal/move"
)

const ember = "github.com/lantervale/ember/"

// rules are the mechanical changes of "ember without CSS" (ember#867), in
// the order its phases ask for them. The names are those of decision 0299.
func rules() []move.Rule {
	return slices.Concat(folders(), names())
}

// folders are the rules that move a whole folder.
func folders() []move.Rule {
	return []move.Rule{
		{
			Name:  "computed",
			About: "the folder ui/internal/style is ui/internal/computed",
			From:  ember + "ui/internal/style",
			To:    ember + "ui/internal/computed",
		},
		engineFolder("outline"),
		engineFolder("orient"),
		{
			Name:  "computed-internal",
			About: "the folder ui/internal/computed is internal/computed",
			From:  ember + "ui/internal/computed",
			To:    ember + "internal/computed",
		},
		engineFolder("dom"),
		engineFolder("values"),
		engineFolder("counterstyles"),
		engineFolder("fontfaces"),
		engineFolder("conditions"),
		engineFolder("selectors"),
		engineFolder("rules"),
		{
			Name:  "css",
			About: "the folder ui/css goes in the package css, which no longer passes its names on",
			From:  ember + "ui/css",
			To:    ember + "css",
			Merge: &move.Merge{
				Files: map[string]string{
					"inspect.go": "documentinspect.go",
				},
				Names: map[string]string{
					"blockOf":         "copiedBlockOf",
					"decorationLines": "copiedDecorationLines",
					"spacingText":     "copiedSpacingText",
				},
			},
		},
		{
			Name:  "kit",
			About: "the folder ui/kit is kit",
			From:  ember + "ui/kit",
			To:    ember + "kit",
		},
		engineFolder("shard"),
		engineFolder("sheettest"),
		{
			Name:  "uichrome",
			About: "the folder ui/internal/chrome is internal/uichrome, where the tests of css reach it",
			From:  ember + "ui/internal/chrome",
			To:    ember + "internal/uichrome",
		},
	}
}

// engineFolder is the rule that moves the engine's package name from
// ui/internal to ember/internal.
func engineFolder(name string) move.Rule {
	return move.Rule{
		Name:  name,
		About: "the folder ui/internal/" + name + " is internal/" + name,
		From:  ember + "ui/internal/" + name,
		To:    ember + "internal/" + name,
	}
}

// names are the rules that move names from one package to another.
func names() []move.Rule {
	return []move.Rule{
		{
			Name:  "text",
			About: "what takes or gives CSS text leaves ui for css: ui.Style is css.Style, n.SetStyle(s) is css.SetStyle(n, s)",
			From:  ember + "ui",
			To:    ember + "css",
			Names: map[string]string{
				"CSS":        "CSS",
				"Style":      "Style",
				"Stylesheet": "Stylesheet",

				"CSSPrepared":      "CSSPrepared",
				"PreparedSheet":    "PreparedSheet",
				"PrepareSheet":     "PrepareSheet",
				"FetchSheets":      "FetchSheets",
				"SheetFetcher":     "SheetFetcher",
				"KeepParsedSheets": "KeepParsedSheets",
				"KeptSheets":       "KeptSheets",

				// css.Media is the medium.
				"Media": "InMedia",

				"Node.SetStyle":                      "SetStyle",
				"Document.AddSheet":                  "AddSheet",
				"Document.InsertSheet":               "InsertSheet",
				"Document.ComputedStyle":             "ComputedStyle",
				"Document.ComputedValue":             "ComputedValue",
				"Document.ComputedValueBeforeLayout": "ComputedValueBeforeLayout",
				"Document.ComputedPseudoValue":       "ComputedPseudoValue",
				"Document.AddPrepared":               "AddPrepared",
				"Document.InsertPrepared":            "InsertPrepared",
				"Document.MatchedRules":              "MatchedRules",
				"Document.RegisterProperty":          "RegisterProperty",
				"Document.RegisteredProperties":      "RegisteredProperties",
				"Document.Animate":                   "Animate",
				"Sheet.Media":                        "MediaText",
				"Sheet.InsertRule":                   "InsertRule",
				"Sheet.Replace":                      "Replace",
				"Sheet.SetMedia":                     "SetMedia",
				"Sheet.Text":                         "Text",
			},
			Common: []string{"Animate", "Media", "Replace", "Text"},
		},
		{
			Name:  "elements",
			About: "the constructors named after a tag leave ui for html: ui.Div is html.Div",
			From:  ember + "ui",
			To:    ember + "html",
			Names: move.Same(
				"A", "Abbr", "Address", "Article", "Aside", "B", "Bdi", "Bdo", "Big", "Blockquote", "Br",
				"Button", "Canvas", "Caption", "Center", "Cite", "Code", "Col", "Colgroup", "Data", "Dd",
				"Del", "Details", "Dfn", "Dialog", "Div", "Dl", "Dt", "Em", "Fieldset", "Figcaption", "Figure",
				"Font", "Footer", "Form", "H1", "H2", "H3", "H4", "H5", "H6", "Header", "Hgroup", "Hr", "I",
				"Iframe", "Img", "Input", "Ins", "Kbd", "Label", "Legend", "Li", "Main", "Mark", "Menu",
				"Meter", "Nav", "Ol", "Optgroup", "P", "Picture", "Pre", "Progress", "Q", "Rb", "Rp",
				"Rt", "Rtc", "Ruby", "S", "Samp", "Search", "Section", "Select", "Small", "Source", "Span",
				"Strong", "Sub", "Summary", "Sup", "Svg", "Table", "Tbody", "Td", "Textarea", "Tfoot", "Th",
				"Thead", "Time", "Tr", "U", "Ul", "Var",
			),
		},
		{
			Name:       "remove",
			About:      "a node is taken out by a call on it: parent.Remove(child) is child.Remove()",
			From:       ember + "ui",
			OnArgument: []string{"Node.Remove"},
		},
		{
			Name: "box",
			About: "a page says where its nodes are: n.Box() is doc.BorderBox(n), for the one Document at hand; " +
				"where another holds n, the box is empty",
			From:     ember + "ui",
			OnBeside: map[string]string{"Node.Box": "Document.BorderBox"},
		},
		{
			Name: "node",
			About: "a node has the methods an app needs: n.Tag() is n.TagName(), n.SetID(id) is " +
				"n.SetAttr(\"id\", id); Walk, Style, Classes, Index, Attrs, Markup, SetMarkup, ExactNames, " +
				"SetExactNames and Behaviour are listed, with what to write",
			From: ember + "ui",
			Respelled: map[string]move.Spelling{
				"Node.Tag":   {Method: "TagName", Without: "String"},
				"Node.SetID": {Method: "SetAttr", First: `"id"`},
			},
			ByHand: map[string]string{
				"Node.Walk":    "for d := range n.Descendants(), which begins below n",
				"Node.Style":   `style, _ := n.Attr("style")`,
				"Node.Classes": `strings.Fields of n.Attr("class"), or n.HasClass`,
				"Node.Index":   "slices.Index(n.Parent().Children(), n)",

				"Node.Attrs":         "for a := range dom.AttributesOf(n), which gives id, class and style too",
				"Node.Markup":        "ui.PictureOf(n), the address of the picture it shows",
				"Node.SetMarkup":     "another html.Svg in its place",
				"Node.ExactNames":    "dom.NamespaceOf(n), for whether it is of HTML",
				"Node.SetExactNames": "the option ui.ExactNames() of the Document",
				"Node.Behaviour":     "ui.BehaviourOf(n)",
			},
		},
	}
}
