package css

const kwAuto = "auto"

type Token struct{ Text string }

func (t Token) auto() bool { return t.Text == kwAuto }
