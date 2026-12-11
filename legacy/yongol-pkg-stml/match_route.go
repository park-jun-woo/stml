//ff:func feature=stml type=util control=iteration dimension=1
//ff:what matchRoute — 고정 경로가 경로 패턴에 맞는가(":X"는 아무 마디, ":X?"는 끝에서 없어도 됨)
package stml

import "strings"

// matchRoute reports whether the static path matches pattern: literal
// segments are equal, ":X" matches any one segment, ":X?" any one or none
// at the end.
func matchRoute(pattern, path string) bool {
	ps, us := routeParts(pattern), routeParts(path)
	if len(us) > len(ps) {
		return false
	}
	for i, p := range ps {
		switch {
		case i >= len(us):
			return strings.HasSuffix(p, "?") && matchRoute(strings.Join(ps[i+1:], "/"), "")
		case !strings.HasPrefix(p, ":") && p != us[i]:
			return false
		}
	}
	return true
}
