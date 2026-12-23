package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedLength is a longhand of one length-percentage or sizing keyword
// described in three parts: read as a specified length, resolved on the
// element, stored in the field get reads, interpolating as how says. Every
// length longhand of the table is one (lengthField).
func describedLength(
	get func(*computed.Computed) *computed.Length,
	how interp[computed.Length],
) described[specifiedLength, computed.Length] {
	return described[specifiedLength, computed.Length]{
		read:    one(readLength),
		resolve: (*ctx).resolveLength,
		store:   get,
		how:     how,
		write:   sizeText,
	}
}
