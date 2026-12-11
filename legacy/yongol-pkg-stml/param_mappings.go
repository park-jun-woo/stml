//ff:func feature=stml type=util control=iteration dimension=1
//ff:what paramMappings — 사이트의 모든 경로 마디 짝 목록(data-link, 페이지 이름 data-redirect, 사이트맵 동적 그룹), 대상이 있는 것만
package stml

// paramMappings collects every mapping whose target page exists:
// data-link (+params) on pages and layouts, page-name data-redirect
// (+params) on pages, and sitemap dynamic groups.
func paramMappings(site *Site) []paramMapping {
	var out []paramMapping
	for _, v := range walkSite(site) {
		if t := linkTarget(site, v.El); t != nil {
			out = append(out, paramMapping{Attr: "data-link-params", Target: t, Binds: v.El.LinkParams, Pos: v.El.Link.Pos, RouteSource: v.Page != nil})
		}
		if t := redirectPage(site, v.El); t != nil {
			out = append(out, paramMapping{Attr: "data-redirect-params", Target: t, Binds: v.El.RedirectParams, Pos: v.El.Redirect.Pos, RouteSource: true})
		}
	}
	for _, it := range sitemapItems(site) {
		if it.Group != nil && it.Group.Link != nil && site.Page(it.Group.Link.Name) != nil {
			out = append(out, paramMapping{Attr: "data-link-params", Target: site.Page(it.Group.Link.Name), Binds: it.Group.LinkParams, Pos: it.Group.Link.Pos})
		}
	}
	return out
}
