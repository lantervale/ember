//ember:token-free
package css

import "github.com/lantervale/ember/internal/values"

// languageImageWriter writes an image's text from its tree (imageTextOf).
type languageImageWriter struct{}

//nolint:gochecknoinits // the language plugs itself in
func init() { ImageWriterPlug = languageImageWriter{} }

func (languageImageWriter) Text(el ImageElement, s values.Image) string {
	return imageTextOf(el, s)
}
