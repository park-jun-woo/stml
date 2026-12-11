//ff:func feature=stml type=util control=iteration dimension=1
//ff:what hasAncestor — 바깥 요소 중 조건을 만족하는 것이 있는가
package stml

// hasAncestor reports whether some element of anc satisfies ok.
func hasAncestor(anc []*Element, ok func(*Element) bool) bool {
	for _, a := range anc {
		if ok(a) {
			return true
		}
	}
	return false
}
