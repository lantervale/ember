package css //nolint:testpackage // reads computed styles off dom

import (
	"github.com/lantervale/ember/ui/internal/computed"
)

// customText is the text of c's custom property name, "" without one.
func customTextOf(c *computed.Computed, name string) string {
	custom, _ := c.Customs.Get(name)

	return customValueText(custom.Value)
}

// taintsOf are the names of c's tainted custom properties, nil with none,
// as the Tainted map held them.
func taintsOf(c *computed.Computed) map[string]bool {
	var taints map[string]bool
	for name, custom := range c.Customs.All() {
		if !custom.Tainted {
			continue
		}
		if taints == nil {
			taints = map[string]bool{}
		}
		taints[name] = true
	}

	return taints
}
