//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.peekAt — n개 앞 토큰(끝을 넘으면 EOF 토큰)
package stml

// peekAt returns the token n positions ahead; past the end it returns the
// trailing EOF token.
func (p *guardParser) peekAt(n int) guardToken {
	i := p.pos + n
	if i >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[i]
}
