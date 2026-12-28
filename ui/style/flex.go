package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// NumberValue is what a property that takes a number is given: the number, a
// keyword of the cascade, or a late value.
type NumberValue interface {
	int | float64 | Keyword | *Late[Dim]
}

// FlexGrow is the share an element takes of the room left in its flex container,
// beside the shares of the others; 0, what it has by itself, takes none.
func FlexGrow[V NumberValue](share V) Declaration {
	return declareNumber("flex-grow", share)
}

// FlexShrink is the share an element gives back when its flex container is too
// small; 0 keeps its size, and it has 1 by itself.
func FlexShrink[V NumberValue](share V) Declaration {
	return declareNumber("flex-shrink", share)
}

// FlexBasis is the size an element has along its flex container before it grows or
// shrinks, Auto its width or its height.
func FlexBasis[V SizeValue](size V) Declaration {
	return declare[Size]("flex-basis", size)
}

// Flex is how an element shares the room of its flex container. Flex(1, 1, Px(0))
// shares it whatever the contents are, Flex(0, 0, Auto) keeps the element's size.
func Flex[G, S NumberValue, B SizeValue](grow G, shrink S, basis B) Group {
	return Group{
		FlexGrow(grow),
		FlexShrink(shrink),
		FlexBasis(basis),
	}
}

// CenterChildren puts what an element holds in its middle, across and down: a flex
// container, its AlignItems and its JustifyContent AlignCenter. The children stand side by
// side, or one under the other with FlexDirection(FlexColumn) beside it. To centre down the
// window, the element has the window's height.
func CenterChildren() Group {
	return Group{
		Display(DisplayFlex),
		AlignItems(AlignCenter),
		JustifyContent(AlignCenter),
	}
}

func declareNumber(name string, value any) Declaration {
	switch number := value.(type) {
	case int:
		return declare[Dim](name, values.Num(float64(number)))
	case float64:
		return declare[Dim](name, values.Num(number))
	default:
		return declare[Dim](name, value)
	}
}

// OrderPlace is what a late Order settles to: a whole number.
type OrderPlace = values.Whole

// OrderValue is what Order is given: a whole number, a keyword of the cascade, or a
// late value.
type OrderValue interface {
	int | Keyword | *Late[OrderPlace]
}

// Order is where an item of a flex container or a grid is laid out among the others,
// the lowest first, 0 where it is not given.
func Order[V OrderValue](value V) Declaration {
	number, isNumber := any(value).(int)
	if !isNumber {
		return declare[OrderPlace](computed.PropOrder, value)
	}

	return declare[OrderPlace](computed.PropOrder, wholeNumber(number))
}
