//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// describedOn is a longhand the element works out, described in three
// parts: read as its specified value with nothing of the element, resolved
// on the element by resolve, stored in the field get reads, interpolating
// as how says. The longhands of one length-percentage, a keyword or two
// beside it, are these: their readers are in readelement.go, their
// resolves in resolveelement.go.
func describedOn[Specified, Computed any](
	get func(*computed.Computed) *Computed,
	resolve func(x *ctx, s Specified) Computed,
	how interp[Computed],
) described[Specified, Computed] {
	return described[Specified, Computed]{resolve: resolve, store: get, how: how}
}
