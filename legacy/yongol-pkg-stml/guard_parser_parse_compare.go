//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.parseCompare — 참조 뒤 비교 연산자와 값을 읽는다(소수는 이어 붙인다)
package stml

import "fmt"

// parseCompare parses op value after ref. A decimal ("2.5") lexes as
// ident "." ident and is joined here; Quoted tells the string "3" from the
// number 3.
func (p *guardParser) parseCompare(ref Source) (*GuardExpr, error) {
	op := p.advance().text
	v := p.peek()
	if v.kind != tokIdent && v.kind != tokString {
		return nil, &guardError{off: v.off, msg: fmt.Sprintf("expected a value after %q", op)}
	}
	p.advance()
	value := v.text
	if v.kind == tokIdent && isNumber(value) && p.peek().kind == tokDot && isNumber(p.peekAt(1).text) {
		p.advance()
		value += "." + p.advance().text
	}
	return &GuardExpr{Kind: GuardCompare, Ref: ref, Op: op, Value: value, Quoted: v.kind == tokString}, nil
}
