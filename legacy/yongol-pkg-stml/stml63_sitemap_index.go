//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml63SitemapIndex — data-index가 하나뿐이고, 그 페이지 경로에 필수 마디가 없는가
package stml

import "fmt"

// stml63SitemapIndex reports a second data-index ("/" goes to one page) and
// an index page whose route needs a value (legacy TM-42).
func stml63SitemapIndex(site *Site) []finding {
	var out []finding
	n := 0
	for _, it := range sitemapItems(site) {
		if !it.Index || it.Page == nil {
			continue
		}
		if n++; n > 1 {
			out = append(out, finding{Pos: it.Page.Pos, Message: "a second data-index", Advice: "\"/\" goes to one page; keep one data-index"})
		}
		if p := site.Page(it.Page.Name); p != nil && len(requiredSegments(RouteSegments(RoutePath(p)))) > 0 {
			out = append(out, finding{Pos: it.Page.Pos, Message: fmt.Sprintf("the index page %q needs route values (%s)", p.Name, RoutePath(p)), Advice: "Make a page without required segments the index"})
		}
	}
	return out
}
