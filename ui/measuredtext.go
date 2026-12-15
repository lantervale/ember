package ui

import "github.com/lantervale/ember/ui/internal/fonts"

// DefaultKeptMeasuredText is how much measured text each Document's
// fonts keep until KeepMeasuredText says otherwise.
const DefaultKeptMeasuredText = fonts.DefaultKeptMeasures

// keptMeasuredText is what KeepMeasuredText set.
//
//nolint:gochecknoglobals // a program's setting for the Documents it makes
var keptMeasuredText = DefaultKeptMeasuredText

// KeepMeasuredText sets how much text, in bytes, the fonts of each
// Document made from now on keep measured across its layouts: memory
// against the time a word seen before takes to shape again. 0 keeps
// none; DefaultKeptMeasuredText is the default.
func KeepMeasuredText(limit int) { keptMeasuredText = max(limit, 0) }

// keepMeasuredText applies the setting to a new Document's fonts.
func (d *Document) keepMeasuredText() { d.fonts.KeepMeasured(keptMeasuredText) }
