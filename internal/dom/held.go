package dom

// Hold notes that the Document keeps n in one of its lists, as a control or as what takes
// the focus, so that taking out n, or what it stands in, is told as such (HeldGone). What
// n stands in keeps the note when n goes: it may be told once more for nothing.
func Hold(n *Node) {
	for ; n != nil && !n.pipe.holds; n = n.parent {
		n.pipe.holds = true
	}
}
