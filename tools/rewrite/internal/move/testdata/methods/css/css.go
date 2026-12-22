// Package css is where they go, as functions.
package css

import "github.com/lantervale/ember/ui"

func SetStyle(n *ui.Node, css string) { n.SetStyle(css) }

func AddSheet(d *ui.Document, text string, more ...string) *ui.Sheet {
	return d.AddSheet(text, more...)
}
