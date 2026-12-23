package uses

import "github.com/lantervale/ember/ui"

func value(n *ui.Node) func(string) { return n.SetStyle }
