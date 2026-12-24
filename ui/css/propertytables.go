//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// What CSS says of its properties by name, which internal/properties holds for the
// engine and the language.
//
//nolint:gochecknoglobals // aliases of the tables
var (
	knownProperties = properties.Known
	shorthands      = properties.Shorthands
	logical         = properties.Logical
	flowShorthands  = properties.FlowShorthands
	order           = properties.Order
	orderIndex      = properties.Index
	leading         = properties.Leading
)

type flow = properties.Flow

func flowOf(s *computed.Computed) flow { return properties.FlowOf(s) }

func physical(name string, f flow) string { return properties.Physical(name, f) }

func longhandsOf(name string) []string { return properties.Longhands(name) }
