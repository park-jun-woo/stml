//ff:func feature=stml type=util control=iteration dimension=1
//ff:what routeRead — 범위의 요소가 route 마디 하나를 읽는지
package stml

// routeRead reports whether an element of s reads ctx["route"][name].
func routeRead(s *scope, name string) bool {
	for _, el := range s.Elements {
		if readsPath(el, KeyRoute, name) {
			return true
		}
	}
	return false
}
