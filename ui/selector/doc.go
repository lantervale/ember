// Package selector names the elements a rule is for, written from Go with no
// text (decision 0299). The stylesheet language, css, reads its text into these
// selectors, and the engine matches elements against them alone: they are
// defined under ui/internal and named here by alias, with their constructors.
package selector
