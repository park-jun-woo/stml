//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml54NavTarget — 레이아웃 data-nav 대상이 풀리고, 페이지라면 필수 경로 마디가 없는가
package stml

import "fmt"

// stml54NavTarget reports a layout data-nav that does not resolve, or that
// names a page whose route has a required segment: a static menu entry has
// no value to fill it (legacy TM-36).
func stml54NavTarget(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		n := v.El.Nav
		if n == nil {
			continue
		}
		if msg := targetProblem(site, n.Name); msg != "" {
			out = append(out, finding{Pos: n.Pos, Message: "data-nav: " + msg, Advice: "Use a page name or a path some page is mounted at"})
			continue
		}
		if p := site.Page(n.Name); p != nil && len(requiredSegments(RouteSegments(RoutePath(p)))) > 0 {
			out = append(out, finding{Pos: n.Pos, Message: fmt.Sprintf("data-nav page %q needs route values (%s)", p.Name, RoutePath(p)), Advice: "Link to it with data-link and data-link-params instead"})
		}
	}
	return out
}
