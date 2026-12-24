package values

// RuleInset is a gap rule's inset as declared: overlap-join, or a length.
type RuleInset struct {
	OverlapJoin bool
	Length      Size
}
