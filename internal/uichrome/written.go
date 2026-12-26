//go:build chrome

package uichrome

import "encoding/json"

// Written is what a style in Chrome gives for the property name once it is set to
// value: "" where Chrome refuses it, and for a shorthand it does not write whole,
// as border-bottom: none.
func (s *Session) Written(name, value string) string {
	s.t.Helper()
	written, _ := s.declares(name, value)

	return written
}

// Takes reports whether a style in Chrome holds something for the property name
// once it is set to value.
func (s *Session) Takes(name, value string) bool {
	s.t.Helper()
	_, held := s.declares(name, value)

	return held > 0
}

// declares sets the property name to value on a style of its own: how Chrome writes
// it, and how many longhands it holds.
func (s *Session) declares(name, value string) (string, int) {
	s.t.Helper()
	arguments, err := json.Marshal([]string{name, value})
	if err != nil {
		s.t.Fatal(err)
	}

	var declared struct {
		Written string
		Held    int
	}
	s.Eval(`(([name, value]) => {
		const style = document.createElement("div").style;
		style.setProperty(name, value);
		return {written: style.getPropertyValue(name), held: style.length};
	})(`+string(arguments)+`)`, &declared)

	return declared.Written, declared.Held
}
