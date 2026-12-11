//ff:func feature=stml type=util control=iteration dimension=1
//ff:what segmentNames — 경로 패턴의 파라미터 이름 집합
package stml

// segmentNames returns the parameter names of pattern.
func segmentNames(pattern string) map[string]bool {
	names := map[string]bool{}
	for _, s := range RouteSegments(pattern) {
		names[s.Name] = true
	}
	return names
}
