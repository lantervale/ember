package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// noBox is display: none, over whatever else is said of an element.
//
//nolint:gochecknoglobals // made once, for every closed modal
var noBox = rules.NewDeclaration(rules.Parts{
	Name:      "display",
	Specified: values.NewDisplay(values.DisplayParts{Type: computed.DisplayNone}),
	Read:      true,
	Important: true,
})

// closedModal hides n while it is a modal that is closed, whatever its style says, as a
// closed disclosure hides what it holds. A dialog of HTML is left to its sheet, where a page
// may show it closed.
func (m *matcher) closedModal(n *dom.Node) {
	if !dom.ClosedModal(n) {
		return
	}

	from := len(m.decls)
	m.decls = append(m.decls, &noBox)
	m.group(from, applied{level: agentImportant})
}
