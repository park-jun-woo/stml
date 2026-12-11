//ff:func feature=stml type=util control=iteration dimension=1
//ff:what RouteSegments — 경로 패턴의 파라미터 마디 목록(":Name", ":Name?")
package stml

import "strings"

// RouteSegments returns the parameter segments of a route pattern in
// order. Names keep their case: react-router's params are case-sensitive.
func RouteSegments(pattern string) []RouteSegment {
	var out []RouteSegment
	for _, seg := range strings.Split(pattern, "/") {
		if !strings.HasPrefix(seg, ":") {
			continue
		}
		name := strings.TrimPrefix(seg, ":")
		out = append(out, RouteSegment{Name: strings.TrimSuffix(name, "?"), Optional: strings.HasSuffix(name, "?")})
	}
	return out
}
