//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml41RouteParamMissing — 페이지가 읽는 route.<이름>마다 페이지 경로에 그 마디가 있는가
package stml

import "fmt"

// stml41RouteParamMissing reports a route.<Name> source whose name is not a
// segment of the page's route (legacy TM-27, case-exact): the value is
// always undefined.
func stml41RouteParamMissing(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		route := RoutePath(p)
		segs := segmentNames(route)
		for _, s := range pageSources(p) {
			if s.Kind == SourceRoute && !segs[s.Name] {
				out = append(out, finding{Pos: s.Pos, Message: fmt.Sprintf("route.%s is not a segment of this page's route %s", s.Name, route), Advice: "Add :" + s.Name + " to data-route, or fix the name (case matters)"})
			}
		}
	}
	return out
}
