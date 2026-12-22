// Package ui uses style in each way a file can.
package ui

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/style"
	"github.com/lantervale/ember/ui/internal/style/units"
)

type embedding struct {
	style.Style
	name string // the element's
}

func plain() embedding {
	wide := embedding{
		Style: style.Style{Width: units.Px(1)}, // as style.Style
		name:  strings.TrimSpace(style.Look),   // its look
	}

	return wide
}
