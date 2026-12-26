package css

// nameFirst is the arguments of anchor() or anchor-size() as Chrome writes
// them: the anchor's --name before its side or size, the fallback after
// its comma as given.
func nameFirst(args []Component) []Component {
	end := len(args)
	for i, c := range args {
		if c.Kind == Comma {
			end = i
			break
		}
	}

	var name, rest []Component
	for _, c := range args[:end] {
		switch {
		case c.Kind == Whitespace:
		case dashed(c) && name == nil:
			name = append(name, c)
		default:
			rest = append(rest, c)
		}
	}
	if name == nil || len(rest) == 0 {
		return args
	}

	space := Component{Token: Token{Kind: Whitespace, Text: " "}}
	out := append([]Component{}, name...)
	for _, c := range rest {
		out = append(out, space, c)
	}
	return append(out, args[end:]...)
}
