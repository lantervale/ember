package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedOn is a longhand the element works out, described in three
// parts: read as its specified value with nothing of the element, resolved
// on the element by resolve, stored in the field get reads, interpolating
// as how says. The longhands of one length-percentage, a keyword or two
// beside it, are these: their readers are in readelement.go, their
// resolves in resolveelement.go.
func describedOn[Specified, Computed any](
	get func(*computed.Computed) *Computed,
	read func(v []Component) (Specified, bool),
	resolve func(x *ctx, s Specified) Computed,
	how interp[Computed],
) described[Specified, Computed] {
	return described[Specified, Computed]{read: read, resolve: resolve, store: get, how: how}
}

// onElement is a described longhand of the element in the table's shape,
// settled late on the element where its value is read through variables
// (late.go), as width is; a coloured one keeps the token path (lateOnce).
func onElement[Specified, Computed any](
	get func(*computed.Computed) *Computed,
	read func(v []Component) (Specified, bool),
	resolve func(x *ctx, s Specified) Computed,
	how interp[Computed],
) prop {
	return describedOn(get, read, resolve, how).lateProp()
}
