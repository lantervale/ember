package css

import (
	"fmt"

	"github.com/lantervale/ember/internal/computed"
)

const propWillChange = "will-change"

// checkWillChange takes auto, or names by commas, those of no property too, as in Chrome.
func checkWillChange(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwAuto) {
		return nil
	}

	return commaList(single(willChangeName))(v)
}

func willChangeName(c Component) error {
	reserved := isWord(c, kwAuto, kwNone, "all", propWillChange, "default") || globalKeyword([]Component{c}) != ""
	if c.Kind == Ident && !reserved {
		return nil
	}

	return fmt.Errorf("will-change takes auto or names of properties, found %q", c.String())
}

func readWillChange(v []Component) computed.WillChange {
	if isWord(v[0], kwAuto) {
		return computed.WillChange{}
	}

	var names []string
	for _, c := range v {
		if c.Kind == Ident {
			names = append(names, c.Text)
		}
	}

	return computed.NewWillChange(names)
}
