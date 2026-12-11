//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.peek — 현재 토큰(소비하지 않음)
package stml

// peek returns the current token without consuming it.
func (p *guardParser) peek() guardToken {
	return p.peekAt(0)
}
