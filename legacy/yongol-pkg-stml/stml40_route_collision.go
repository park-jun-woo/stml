//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml40RouteCollision — 두 페이지가 같은 경로(파라미터 이름 무시)에 놓이는가
package stml

import "fmt"

// stml40RouteCollision reports a page whose route matches the same URLs as
// an earlier page's (parameter names ignored): one URL, two screens.
func stml40RouteCollision(site *Site) []finding {
	var out []finding
	first := map[string]*Page{}
	for _, p := range site.Pages {
		shape := routeShape(RoutePath(p))
		if prev, ok := first[shape]; ok {
			out = append(out, finding{Pos: rootPos(p), Message: fmt.Sprintf("page %q is mounted at %s, the same route as page %q", p.Name, RoutePath(p), prev.Name), Advice: "Give one of them a different data-route"})
			continue
		}
		first[shape] = p
	}
	return out
}
