package ui

import (
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// styleText is css.Style.
func styleText(text string) Arg {
	return option(func(n *Node) {
		before := strings.TrimRight(strings.TrimSpace(dom.StyleText(n)), ";")
		if before != "" {
			text = before + "; " + text
		}
		n.SetAttr("style", text)
	})
}

// addSheet is css.AddSheet.
func addSheet(d *Document, text string, opts ...SheetOption) *Sheet {
	return d.insertSheet(nil, text, opts...)
}
