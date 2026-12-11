//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml42RouteSegmentUnused — data-route의 파라미터 마디를 아무 route.* 원천도 읽지 않는가(권고)
package stml

import "fmt"

// stml42RouteSegmentUnused reports a parameter segment of a declared
// data-route that no route.<Name> source on the page reads (legacy TM-28):
// the URL carries a value the screen ignores.
func stml42RouteSegmentUnused(site *Site) []finding {
	var out []finding
	for _, p := range site.Pages {
		r := p.Root()
		if r == nil || r.Route == nil {
			continue
		}
		reads := sourceNames(pageSources(p), SourceRoute)
		for _, s := range RouteSegments(r.Route.Name) {
			if !reads[s.Name] {
				out = append(out, finding{Pos: r.Route.Pos, Message: fmt.Sprintf("segment :%s of data-route is read by no route.%s", s.Name, s.Name), Advice: "Read it (data-param-*=\"route." + s.Name + "\") or drop it from the route"})
			}
		}
	}
	return out
}
