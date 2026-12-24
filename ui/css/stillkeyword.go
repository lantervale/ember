//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// stillKeyword is a keyword longhand that stands still while an animation or
// a transition moves it, as direction, writing-mode and unicode-bidi do:
// described as every keyword is (describedKeyword), read once at parse, its
// anim still.
func stillKeyword[T comparable](get func(*computed.Computed) *T, m map[string]T) prop {
	p := describedKeyword(get).lateProp(keywords(m))
	p.anim = anim{kind: still}

	return p
}
