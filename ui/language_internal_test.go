package ui

import (
	"strings"
)

// styleText is css.Style.
func styleText(text string) Arg {
	return option(func(n *Node) {
		before := strings.TrimRight(strings.TrimSpace(n.Style()), ";")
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
