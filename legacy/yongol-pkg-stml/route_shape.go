//ff:func feature=stml type=util control=iteration dimension=1
//ff:what routeShape — 경로 패턴에서 파라미터 이름을 지운 모양(":", ":?")
package stml

import "strings"

// routeShape returns pattern with parameter names erased, so two patterns
// that match the same URLs compare equal.
func routeShape(pattern string) string {
	segs := strings.Split(pattern, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, ":") {
			segs[i] = ":" + strings.Repeat("?", strings.Count(s, "?"))
		}
	}
	return strings.Join(segs, "/")
}
