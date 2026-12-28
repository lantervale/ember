package conditions

// answer is a condition's, as Media Queries 4 has it: a feature ui doesn't
// know is neither true nor false, and stays so under not.
type answer int8

const (
	no answer = iota - 1
	unknown
	yes
)

func answerOf(holds bool) answer {
	if holds {
		return yes
	}

	return no
}
