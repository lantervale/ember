package dom

func IDHash(n *Node) uint32                    { return n.IDHash() }
func PseudoOf(n *Node) Pseudo                  { return n.Pseudo() }
func Generated(n *Node) bool                   { return n.Generated() }
func SetGenerated(n *Node, children []*Node)   { n.SetGenerated(children) }
func SetShadow(n *Node, text string, on bool)  { n.SetShadow(text, on) }
func StateOf(n *Node) State                    { return n.State() }
func SetState(n *Node, f State, on bool)       { n.SetState(f, on) }
func Forget(n *Node)                           { n.Forget() }
func SetStyled(n *Node, d any, count, before int) { n.SetStyled(d, count, before) }
func SetBehaviour(n *Node, b Behaviour)        { n.SetBehaviour(b) }
