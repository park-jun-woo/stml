//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleRouteCollision — 두 페이지가 같은 경로(마디 이름 빼고)에 걸리면 진단한다(STV-027)
package stml

import "fmt"

// ruleRouteCollision reports a page whose route matches the route of an
// earlier page (by name).
func ruleRouteCollision(f *facts) []finding {
	seen := map[string]*Page{}
	var out []finding
	for _, p := range f.Site.Pages {
		shape := routeShape(p.Route)
		if q := seen[shape]; q != nil {
			out = append(out, finding{p.RoutePos, fmt.Sprintf("page %s has route %s, which page %s is mounted at too", p.Name, p.Route, q.Name), "Give each page its own route"})
			continue
		}
		seen[shape] = p
	}
	return out
}
