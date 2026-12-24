//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// describedLength is a longhand of one length-percentage or sizing keyword
// described in three parts: read as a specified length, resolved on the
// element, stored in the field get reads, interpolating as how says. Every
// length longhand of the table is one.
func describedLength(
	get func(*computed.Computed) *computed.Length,
	how interp[computed.Length],
) described[values.Size, computed.Length] {
	return described[values.Size, computed.Length]{
		resolve: (*ctx).resolveLength,
		store:   get,
		how:     how,
	}
}
