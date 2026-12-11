//ff:func feature=stml type=parser control=sequence
//ff:what guardParser.lifecycleTail — 지금 "."가 참조 끝의 생애주기 낱말을 여는가
package stml

// lifecycleTail reports whether the "." at the current position starts the
// trailing lifecycle keyword of a reference: "units.empty" is a lifecycle
// test, "units.empty.count" a field path.
func (p *guardParser) lifecycleTail() bool {
	if p.peek().kind != tokDot || p.peekAt(1).kind != tokIdent || p.peekAt(2).kind == tokDot {
		return false
	}
	return lifecycles[p.peekAt(1).text]
}
