package selectors

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/dom"
)

// Doubt says what is likely wrong in a selector written in Go, "" for nothing: a name
// written as CSS writes it, with its dot, its # or its brackets, which no element has.
func (s Selector) Doubt() string {
	for _, c := range s.compounds {
		for _, class := range c.classes {
			if name, marked := strings.CutPrefix(class, "."); marked {
				return fmt.Sprintf("selector.Class(%q) matches no element: write selector.Class(%q)", class, name)
			}
		}
		for _, id := range c.ids {
			if name, marked := strings.CutPrefix(id, "#"); marked {
				return fmt.Sprintf("selector.ID(%q) matches no element: write selector.ID(%q)", id, name)
			}
		}
		if name := strings.Trim(c.name, "<>.#"); c.tag == dom.Unknown && name != c.name {
			return fmt.Sprintf("selector.Tag(%q) matches no element: write selector.Tag(%q)", c.name, name)
		}
	}
	return ""
}
