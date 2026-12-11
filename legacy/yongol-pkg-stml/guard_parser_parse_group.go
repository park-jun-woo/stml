//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.parseGroup — "(" guard ")" 를 읽는다
package stml

// parseGroup parses "(" guard ")"; the current token is "(".
func (p *guardParser) parseGroup() (*GuardExpr, error) {
	p.advance()
	inner, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokRParen {
		return nil, &guardError{off: p.peek().off, msg: `missing ")"`}
	}
	p.advance()
	return &GuardExpr{Kind: GuardGroup, Operand: inner}, nil
}
