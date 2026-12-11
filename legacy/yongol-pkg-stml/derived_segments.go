//ff:func feature=stml type=util control=iteration dimension=2
//ff:what derivedSegments — 페이지가 쓰는 route.* 파라미터를 처음 나온 순서로(fetch·options가 쓰면 필수, action만 쓰면 선택)
package stml

// derivedSegments lists the route.<Name> parameters page p consumes, in
// first-appearance order: those of data-fetch and data-options (required)
// first, then those only actions consume (optional).
func derivedSegments(p *Page) []RouteSegment {
	var out []RouteSegment
	seen := map[string]bool{}
	els := pageElements(p)
	for _, pass := range []bool{false, true} {
		for _, el := range els {
			out = appendRouteParams(out, seen, el, pass)
		}
	}
	return out
}
