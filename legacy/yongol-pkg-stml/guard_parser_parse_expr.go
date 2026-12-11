//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what guardParser.parseExpr — term (("&&"|"||") term)* 를 왼쪽 결합으로 읽는다
package stml

// parseExpr parses term (("&&" | "||") term)*, left-associative.
func (p *guardParser) parseExpr() (*GuardExpr, error) {
	left, err := p.parseTerm()
	for err == nil && (p.peek().kind == tokAnd || p.peek().kind == tokOr) {
		op := p.advance().text
		var right *GuardExpr
		right, err = p.parseTerm()
		left = &GuardExpr{Kind: GuardBinary, Op: op, Left: left, Right: right}
	}
	if err != nil {
		return nil, err
	}
	return left, nil
}
