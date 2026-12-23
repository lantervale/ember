// Package style is the typed vocabulary of style: properties and their values,
// rules, sheets, keyframes and transitions, written from Go with no text
// (decision 0299). The stylesheet language, css, reads its text into these
// values, and the engine computes from them alone. The types the engine works
// on are defined under ui/internal and named here by alias, with their
// constructors, as they come: a rule (Rule), a sheet of rules (Sheet), pictures
// (Picture, the image properties), and the properties Width, Display, Cursor,
// Position, TextAlign, AlignItems, JustifyContent, Color, BackgroundColor, the
// paddings, the margins, the gaps and the radii of the corners today.
package style
