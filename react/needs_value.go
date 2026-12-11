//ff:func feature=react type=util control=sequence
//ff:what needsValue — in 항목이 값이 꼭 있어야 하는가(경로 매개변수, 필수 쿼리, 본문 항목 — 선택 쿼리만 아니다)
package react

// needsValue reports whether an in entry matched to p (nil: a body field)
// must have a value before the op is called.
func needsValue(p *Param) bool {
	return p == nil || p.In == "path" || p.Required
}
