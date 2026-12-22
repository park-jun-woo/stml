//ff:func feature=stml type=util control=iteration dimension=1
//ff:what routeShape — 경로의 꼴(마디 이름을 지운 것): 같은 꼴이면 같은 주소에 걸린다
package stml

import "strings"

// routeShape returns route with its segment names dropped: /a/:X and /a/:Y
// match the same URLs.
func routeShape(route string) string {
	segs := strings.Split(route, "/")
	for i, seg := range segs {
		if strings.HasPrefix(seg, ":") {
			segs[i] = ":"
		}
	}
	return strings.Join(segs, "/")
}
