//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// A custom property's computed value is kept by css and passed down by the
// engine, which never opens it: it is the value's text (computed.Custom), but
// for a variable declared in Go, kept in its kind (variables.go). The engine moves a registered one between two of
// its values through the registry's motion, and the inspector and the
// style() queries read the text back here.

// customValueText is the text of v, a custom property's value css kept.
func customValueText(v any) string {
	if settled, typed := v.(*computed.Settled); typed {
		return settledText(settled)
	}
	text, _ := v.(string)

	return text
}
