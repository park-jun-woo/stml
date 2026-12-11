//ff:func feature=stml type=util control=sequence
//ff:what contractPage — 계약 전용 페이지(뿌리에 data-contract)인가
package stml

// contractPage reports whether p is a contract-only page: its root names
// the hand-written React component that implements it.
func contractPage(p *Page) bool {
	r := p.Root()
	return r != nil && r.Contract != nil
}
