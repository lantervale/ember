// Package ui uses style in each way a file can.
package ui

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/computed/units"
)

type embedding struct {
	computed.Style
	name string // the element's
}

func plain() embedding {
	wide := embedding{
		Style: computed.Style{Width: units.Px(1)}, // as style.Style
		name:  strings.TrimSpace(computed.Look),   // its look
	}

	return wide
}
