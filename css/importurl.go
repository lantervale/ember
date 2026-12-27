package css

import "strings"

// refusesImport reports whether an @import whose prelude is cs, without the
// spaces round it, is no rule to a browser: it names no sheet, or its url() has a
// modifier url() does not take. Of one with modifiers it keeps how CSSOM writes it.
func (p *parser) refusesImport(cs []Component) bool {
	if !p.browser {
		return false
	}
	if !namesSheet(cs) {
		p.refuse()
		return false
	}
	sheet := cs[0]
	if err := checkURLModifiers(sheet); err != nil {
		p.warnf(sheet.Pos, "@import: %v", err)
		p.refuse()
		return true
	}

	if len(modifiersInOrder(sheet)) > 0 {
		sourceText(p.sheet).written = importWritten(sheet, cs[1:])
	}

	return false
}

// namesSheet reports whether an @import's prelude begins with a string, or with a
// url() that holds an address.
func namesSheet(cs []Component) bool {
	if len(cs) == 0 {
		return false
	}

	first := cs[0]
	if first.Kind == URL || first.Kind == String {
		return true
	}
	if first.Kind != Function || !strings.EqualFold(first.Text, fnURL) {
		return false
	}
	args := items(first.Args)

	return len(args) > 0 && args[0].Kind == String
}

// importWritten is an @import as CSSOM writes it: the modifiers of its url() in
// their order, and the rest as it was written.
func importWritten(sheet Component, rest []Component) string {
	written := "@import " + urlSpecified("", sheet)
	if after := strings.TrimSpace(join(rest)); after != "" {
		written += " " + after
	}

	return written + ";"
}
