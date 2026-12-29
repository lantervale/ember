package desktop

// unslowed has the system run a capture or a hidden run at its own speed until what it answers is
// called, as nobody sees it. Any other program is slowed as the system sees fit.
func (d *driver) unslowed() func() {
	if !d.scripted {
		return func() {}
	}

	return d.activity("A hidden run of an ember program")
}
