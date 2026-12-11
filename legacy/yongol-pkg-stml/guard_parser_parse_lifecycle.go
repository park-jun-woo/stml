//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.parseLifecycle — 참조 뒤 "." 생애주기 낱말을 읽는다
package stml

// parseLifecycle parses "." lifecycle after ref; the current token is ".".
// parseRef stops at a dot only before a lifecycle keyword or before
// something that is not a name.
func (p *guardParser) parseLifecycle(ref Source) (*GuardExpr, error) {
	p.advance()
	if p.peek().kind != tokIdent {
		return nil, &guardError{off: p.peek().off, msg: `expected a name after "."`}
	}
	return &GuardExpr{Kind: GuardLifecycle, Ref: ref, Lifecycle: p.advance().text}, nil
}
