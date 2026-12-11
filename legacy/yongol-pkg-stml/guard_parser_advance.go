//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.advance — 현재 토큰을 돌려주고 다음으로 넘어간다
package stml

// advance consumes and returns the current token.
func (p *guardParser) advance() guardToken {
	t := p.peek()
	p.pos++
	return t
}
