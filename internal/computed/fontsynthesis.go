package computed

// SynthesisBits are the bits of FontSynthesis the longhand name sets.
func SynthesisBits(name string) FontSynthesis {
	switch name {
	case PropSynthWeight:
		return NoSyntheticBold
	case PropSynthStyle:
		return NoSyntheticItalic | ObliqueOnly
	case PropSynthSmallCaps:
		return NoSyntheticSmallCaps
	case PropSynthPosition:
		return NoSyntheticPosition
	}

	return 0
}
