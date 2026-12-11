//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml62SitemapDuplicate — 한 페이지가 사이트맵에 두 번 나오는가(자리는 하나)
package stml

import "fmt"

// stml62SitemapDuplicate reports a page listed twice in the sitemap
// (legacy TM-40): a page has one place for its breadcrumb and menu
// highlight. Cross references belong to data-link.
func stml62SitemapDuplicate(site *Site) []finding {
	var out []finding
	first := map[string]*Ref{}
	for _, it := range sitemapItems(site) {
		if it.Page == nil {
			continue
		}
		if prev, ok := first[it.Page.Name]; ok {
			out = append(out, finding{Pos: it.Page.Pos, Message: fmt.Sprintf("page %q is already listed at line %d", it.Page.Name, prev.Pos.Line), Advice: "Keep one entry; link from the other place with data-link"})
			continue
		}
		first[it.Page.Name] = it.Page
	}
	return out
}
