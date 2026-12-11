//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml60SitemapPage — 사이트맵 data-page가 있는 페이지인가
package stml

import "fmt"

// stml60SitemapPage reports a sitemap data-page naming no page (legacy
// TM-39).
func stml60SitemapPage(site *Site) []finding {
	var out []finding
	for _, it := range sitemapItems(site) {
		if it.Page != nil && site.Page(it.Page.Name) == nil {
			out = append(out, finding{Pos: it.Page.Pos, Message: fmt.Sprintf("data-page %q is not a page", it.Page.Name), Advice: "Use a page name (file name without .html)"})
		}
	}
	return out
}
