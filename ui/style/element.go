package style

import "github.com/lantervale/ember/internal/rules"

// Element is what a late value may ask of the element it is settled on. The
// engine implements it and records each question asked, so it knows which
// elements can share the answer. Each kind of question comes with the late
// value that needs it; custom properties first.
type Element = rules.Element
