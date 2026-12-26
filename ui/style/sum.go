package style

// Sum is sizes added together, CSS's calc(): Sum(Percent(100), Px(-40)) is all the room
// there is but 40 pixels. Below 0 it counts as 0 where a property takes nothing there,
// as Width does. It is for lengths and percentages: it panics on a size the content or
// the container gives, such as Auto. In a function given to VarInto, a variable that
// holds one leaves the property unset in place of that.
//
//go:noinline
func Sum(first Size, more ...Size) Size {
	sum, adds := Px(0).Plus(first)
	if !adds {
		panic(errNoSum)
	}

	for _, size := range more {
		sum, adds = sum.Plus(size)
		if !adds {
			panic(errNoSum)
		}
	}

	return sum
}

// noSumError is what Sum panics with on a size that is no length or percentage.
type noSumError string

//go:noinline
func (e noSumError) Error() string { return string(e) }

const errNoSum noSumError = "style: a Sum is of lengths and percentages: Auto and the like have no number to add"
