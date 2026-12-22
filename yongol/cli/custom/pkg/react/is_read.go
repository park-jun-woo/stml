//ff:func feature=react type=util control=iteration dimension=2
//ff:what view.isRead — 키를 읽는 요소가 있는가(안 읽는 응답 키는 상수를 만들지 않는다, noUnusedLocals)
package react

// isRead reports whether some element of the view reads key.
func (v *view) isRead(key string) bool {
	for _, el := range v.elements {
		for _, ref := range blockRefs(el.In) {
			if ref.Path[0] == key {
				return true
			}
		}
	}
	return false
}
