package css

const fnColorMix = "color-mix"

// mixedEntry is one colour of color-mix() and its percentage, nil when
// none is written.
type mixedEntry struct {
	colour Component
	pct    *Component
}

// mixArgsWritten is color-mix()'s arguments as the CSSOM writes them:
// each percentage after its colour; of two colours, the one without a
// percentage given what the other leaves of 100%, and an even 50% each
// left out.
func mixArgsWritten(args []Component) []Component {
	parts := splitOn(args, func(c Component) bool { return c.Kind == Comma })
	var method []Component
	head := items(parts[0])
	if len(head) > 0 && isWord(head[0], "in") {
		method = head
		parts = parts[1:]
	}

	entries := make([]mixedEntry, 0, len(parts))
	for _, part := range parts {
		toks := items(part)
		entry := mixedEntry{colour: toks[0]}
		if len(toks) == 2 {
			entry = mixedEntry{colour: toks[0], pct: &toks[1]}
			if isPercentage(toks[0]) {
				entry = mixedEntry{colour: toks[1], pct: &toks[0]}
			}
		}
		entries = append(entries, entry)
	}
	if len(entries) == 2 {
		evenOut(entries)
	}

	var out []Component
	if method != nil {
		out = append(out, withSpaces(method)...)
	}
	for _, entry := range entries {
		if out != nil {
			out = append(out, Component{Token: Token{Kind: Comma}})
		}
		out = append(out, entry.colour)
		if entry.pct != nil {
			out = append(out, Component{Token: Token{Kind: Whitespace, Text: " "}}, *entry.pct)
		}
	}
	return out
}

// evenOut gives the one of two colours without a plain percentage what
// the other's leaves of 100%, and leaves out both when they are 50% each.
func evenOut(entries []mixedEntry) {
	a, b := entries[0].pct, entries[1].pct
	switch {
	case a != nil && b == nil && a.Kind == Percentage:
		rest := percentageOf(100 - a.Num)
		entries[1].pct = &rest
	case a == nil && b != nil && b.Kind == Percentage:
		rest := percentageOf(100 - b.Num)
		entries[0].pct = &rest
	}
	a, b = entries[0].pct, entries[1].pct
	if a != nil && b != nil && isHalf(*a) && isHalf(*b) {
		entries[0].pct = nil
		entries[1].pct = nil
	}
}

func percentageOf(v float64) Component {
	return Component{Token: Token{Kind: Percentage, Num: v}}
}

func isHalf(c Component) bool { return c.Kind == Percentage && c.Num == 50 }

// withSpaces is toks with a space between each two.
func withSpaces(toks []Component) []Component {
	out := make([]Component, 0, 2*len(toks))
	for i, t := range toks {
		if i > 0 {
			out = append(out, Component{Token: Token{Kind: Whitespace, Text: " "}})
		}
		out = append(out, t)
	}
	return out
}
