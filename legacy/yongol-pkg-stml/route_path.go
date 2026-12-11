//ff:func feature=stml type=util control=iteration dimension=1
//ff:what RoutePath — 페이지가 놓이는 경로 패턴(data-route, 없으면 파일 이름과 route.* 파라미터에서 유도)
package stml

import "strings"

// RoutePath returns the route pattern page p is mounted at. data-route
// wins. Otherwise (the legacy derivation): "/<name>", a "-detail" suffix
// mapping to the pluralized parent ("post-detail" → "/posts"), then one
// segment per route.<Name> the page consumes: required (":Name") when a
// data-fetch or data-options consumes it, optional (":Name?") when only
// actions do, required first.
func RoutePath(p *Page) string {
	if r := p.Root(); r != nil && r.Route != nil {
		return r.Route.Name
	}
	path := "/" + p.Name
	if base, ok := strings.CutSuffix(p.Name, "-detail"); ok {
		path = "/" + pluralize(base)
	}
	segs := derivedSegments(p)
	for _, s := range segs {
		if !s.Optional {
			path += "/:" + s.Name
		}
	}
	for _, s := range segs {
		if s.Optional {
			path += "/:" + s.Name + "?"
		}
	}
	return path
}
