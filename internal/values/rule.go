package values

// RuleInset is a gap rule's inset as declared: overlap-join, or a length.
type RuleInset struct {
	OverlapJoin bool
	Length      Size
}

// RuleList is a gap rule's list as declared (CSS Gaps): its first value, the
// one a rule is drawn with, and its entries.
type RuleList[S any] struct {
	First   S
	Entries []RuleEntry[S]
}

// RuleEntry is one entry of a gap rule's list: a value alone, or a repeat()
// of values, auto or a number of times.
type RuleEntry[S any] struct {
	Values []S
	Repeat bool
	Auto   bool
	Times  Dim
}
