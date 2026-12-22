package css

func alignOf(v []Token) int { return len(v) }

func depth(x *ctx, v []Token) int { return x.scale * len(v) }
