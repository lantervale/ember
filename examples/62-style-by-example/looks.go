package main

import "slices"

// looks are the examples by name, in the order the guide shows them.
func looks() map[string]look {
	return map[string]look{
		"column":        column(),
		"card":          card(),
		"button":        button(),
		"grid":          grid(),
		"truncate":      truncate(),
		"sticky":        sticky(),
		"dark":          dark(),
		"transition":    transition(),
		"blur":          blur(),
		"clip":          clip(),
		"badge":         badge(),
		"wrap":          wrap(),
		"sidebar":       sidebar(),
		"ratio":         ratio(),
		"overlay":       overlay(),
		"pulse":         pulse(),
		"gradient-text": gradientText(),
		"zebra":         zebra(),
		"theme":         theme(),
		"glow":          glow(),
	}
}

func names() []string {
	var all []string
	for name := range looks() {
		all = append(all, name)
	}
	slices.Sort(all)

	return all
}
