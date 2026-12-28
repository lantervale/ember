package css

import "github.com/lantervale/ember/internal/rules"

// readOnTheElement is d with its value replaced from its tokens on each element,
// in place of what the parser read or settles of it: written as the else of an
// if(), which the element's reader opens. It is what a typed value is held to.
func readOnTheElement(d *Declaration) Declaration {
	value := sourceOf(d).value()
	answer := []Component{word("else"), {Token: Token{Kind: Colon, Text: ":"}}}
	asked := draft{
		name:  d.Name(),
		value: []Component{{Token: Token{Kind: Function, Text: "if"}, Args: append(answer, value...)}},
	}
	if d.WrittenName() != d.Name() {
		asked.logical = d.WrittenName()
	}

	return rules.NewDeclaration(rules.Parts{
		Name:       d.Name(),
		Logical:    asked.logical,
		Flow:       d.Flow(),
		Important:  d.Important(),
		Origin:     d.Origin(),
		MayInherit: d.MayInherit(),
		Late:       asked.lateOnce(),
		Source:     d.Source(),
	})
}
