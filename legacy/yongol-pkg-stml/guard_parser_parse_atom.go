//ff:func feature=stml type=parser control=selection
//ff:what guardParser.parseAtom — 괄호 묶음, 또는 참조 뒤 비교·생애주기·참 여부를 읽는다
package stml

// parseAtom parses "(" guard ")" | ref [ op value | "." lifecycle ].
func (p *guardParser) parseAtom() (*GuardExpr, error) {
	if p.peek().kind == tokLParen {
		return p.parseGroup()
	}
	ref, err := p.parseRef()
	if err != nil {
		return nil, err
	}
	switch p.peek().kind {
	case tokDot:
		return p.parseLifecycle(ref)
	case tokOp:
		return p.parseCompare(ref)
	default:
		return &GuardExpr{Kind: GuardTruthy, Ref: ref}, nil
	}
}
