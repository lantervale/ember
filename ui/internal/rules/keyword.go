package rules

// Keyword is a keyword of the cascade, which any property takes in place of a
// value of its own.
type Keyword uint8

// The keywords of the cascade; NoKeyword for a value that is none.
const (
	NoKeyword Keyword = iota
	Inherit
	Initial
	Unset
	Revert
	RevertLayer
)

// keywordNames are the keywords as a sheet writes them.
var keywordNames = [...]string{ //nolint:gochecknoglobals // a fixed table
	Inherit:     "inherit",
	Initial:     "initial",
	Unset:       "unset",
	Revert:      "revert",
	RevertLayer: "revert-layer",
}

// KeywordNamed is the keyword of the name, in lower case; NoKeyword for a name
// of none.
func KeywordNamed(name string) Keyword {
	if name == "" {
		return NoKeyword
	}
	for keyword, known := range keywordNames {
		if known == name {
			return Keyword(keyword)
		}
	}

	return NoKeyword
}

func (k Keyword) String() string {
	if int(k) >= len(keywordNames) {
		return ""
	}

	return keywordNames[k]
}

// RollsBack reports whether k gives up what its own declaration would set for
// what the cascade held under it.
func (k Keyword) RollsBack() bool { return k == Revert || k == RevertLayer }
