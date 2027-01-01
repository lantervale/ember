package fonts

import (
	"slices"
	"strings"
)

// metricTwins are fonts of the same widths: on Linux Chrome draws a family that the machine lacks in the first of
// its row that the machine has, as a page asks for Arial where there is Liberation Sans.
//
//nolint:gochecknoglobals // a table, never written
var metricTwins = [][]string{
	{"Arial", "Helvetica", "Liberation Sans", "Arimo"},
	{"Times New Roman", "Times", "Liberation Serif", "Tinos"},
	{"Courier New", "Courier", "Liberation Mono", "Cousine"},
}

// twinOf is the machine's family of the widths of the one called name, which it lacks; nil for none.
func (idx *Installed) twinOf(name string) *installedFamily {
	if idx == nil || idx.order == nil {
		return nil
	}
	for _, twins := range metricTwins {
		named := slices.ContainsFunc(twins, func(twin string) bool { return strings.EqualFold(twin, name) })
		if !named {
			continue
		}
		for _, twin := range twins {
			if family := idx.family(twin); family != nil {
				return family
			}
		}
	}

	return nil
}
