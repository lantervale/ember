package dom

// Hold notes that the Document keeps n in one of its lists, as a control or as what takes
// the focus, so that taking out n, or what it stands in, is told as such (HeldGone). What
// n stands in keeps the note when n goes: it may be told once more for nothing.
func Hold(n *Node) {
	for ; n != nil && !n.pipe.holds; n = n.parent {
		n.pipe.holds = true
	}
}

// Number notes that n numbers something, as a list, an item of one or a counter does, so that
// taking it out, or putting it in, or what it stands in, is told as such (Numbers): the page is
// then numbered again. What n stands in keeps the note when n goes.
func Number(n *Node) {
	for ; n != nil && !n.pipe.numbers; n = n.parent {
		n.pipe.numbers = true
	}
}

// Numbering reports whether n, or something below it, numbered something (Number).
func Numbering(n *Node) bool { return n.pipe.numbers }
