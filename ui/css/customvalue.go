//ember:token-free
package css

// A custom property's computed value is kept by css and passed down by the
// engine, which never opens it: it is the value's text today
// (computed.Custom). The engine moves a registered one between two of
// its values through the registry's motion, and the inspector and the
// style() queries read the text back here.

// customValueText is the text of v, a custom property's value css kept.
func customValueText(v any) string {
	text, _ := v.(string)

	return text
}
