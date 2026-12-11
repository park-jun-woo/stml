//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.parseTerm — "!"? atom 을 읽는다
package stml

// parseTerm parses "!"? atom.
func (p *guardParser) parseTerm() (*GuardExpr, error) {
	if p.peek().kind != tokNot {
		return p.parseAtom()
	}
	p.advance()
	operand, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	return &GuardExpr{Kind: GuardNot, Op: "!", Operand: operand}, nil
}
