package css

type prop struct{ set func(x *ctx, v []Token) }

func (p prop) painted() prop { return p }

func field(get func(*Computed) *int, read func([]Token) int) prop {
	return prop{set: func(x *ctx, v []Token) { *get(x.c) = read(v) }}
}

func own() prop {
	return prop{set: func(x *ctx, v []Token) { x.c.Align = alignOf(v) }}
}

const propDepth = "depth"

var props = func() map[string]prop {
	m := map[string]prop{
		"align": field(func(c *Computed) *int { return &c.Align }, alignOf).painted(),
		propDepth: {
			set: func(x *ctx, v []Token) {
				x.c.Auto = v[0].auto()
				x.c.Depth = depth(x, v)
			},
		},
		"own": own(),
	}
	for _, side := range []string{"top", "left"} {
		m["side-"+side] = field(func(c *Computed) *int { return &c.Depth }, func(v []Token) int { return 0 })
	}

	return m
}()
