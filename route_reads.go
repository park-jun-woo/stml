//ff:func feature=stml type=util control=iteration dimension=1
//ff:what routeReads — 마디를 읽는 요소 수
package stml

// routeReads counts the elements of s reading ctx["route"][name].
func routeReads(s *scope, name string) int {
	n := 0
	for _, el := range s.Elements {
		if readsPath(el, KeyRoute, name) {
			n++
		}
	}
	return n
}
