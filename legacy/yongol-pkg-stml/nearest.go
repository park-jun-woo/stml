//ff:func feature=stml type=util control=iteration dimension=1
//ff:what nearest — 바깥 요소 중 조건을 만족하는 가장 안쪽 것(없으면 nil)
package stml

// nearest returns the innermost element of anc satisfying ok, or nil.
func nearest(anc []*Element, ok func(*Element) bool) *Element {
	for i := len(anc) - 1; i >= 0; i-- {
		if ok(anc[i]) {
			return anc[i]
		}
	}
	return nil
}
