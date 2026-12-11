//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml43LinkTarget — data-link(페이지·레이아웃·사이트맵 동적 그룹)이 있는 페이지를 가리키는가
package stml

import "fmt"

// stml43LinkTarget reports a data-link naming no page (legacy TM-31),
// including the link of a sitemap dynamic menu group.
func stml43LinkTarget(site *Site) []finding {
	var out []finding
	links := []*Ref{}
	for _, v := range walkSite(site) {
		links = append(links, v.El.Link)
	}
	for _, it := range sitemapItems(site) {
		if it.Group != nil {
			links = append(links, it.Group.Link)
		}
	}
	for _, l := range links {
		if l != nil && site.Page(l.Name) == nil {
			out = append(out, finding{Pos: l.Pos, Message: fmt.Sprintf("data-link %q is not a page", l.Name), Advice: "Use a page name (file name without .html)"})
		}
	}
	return out
}
