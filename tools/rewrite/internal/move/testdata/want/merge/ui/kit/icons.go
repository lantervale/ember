// Package kit has the controls.
package kit

import "github.com/lantervale/ember/css"

// Icons are the sheets of the icons.
func Icons() []*css.Sheet {
	var sheets []*css.Sheet
	for _, css := range []string{"a", "b"} {
		sheets = append(sheets, icon(css))
	}

	return sheets
}

func icon(css string) *sheet { return parse(css) }
