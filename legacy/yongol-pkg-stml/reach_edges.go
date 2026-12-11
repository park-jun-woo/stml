//ff:func feature=stml type=util control=iteration dimension=2
//ff:what reachEdges — 페이지에서 갈 수 있는 페이지(요소의 이동 + 사이트맵 경로 표시줄의 윗단계)
package stml

// reachEdges maps each page to the pages it leads to: the targets of its
// elements' data-link, data-nav and data-redirect, and the pages above it
// in the sitemap tree (its breadcrumb links up).
func reachEdges(site *Site) map[*Page][]*Page {
	out := map[*Page][]*Page{}
	for _, v := range walkSite(site) {
		if v.Page == nil {
			continue
		}
		for _, t := range elementTargets(v.El) {
			out[v.Page] = append(out[v.Page], targetPages(site, t)...)
		}
	}
	for _, nav := range sitemapNavs(site) {
		crumbEdges(site, nav.Items, nil, out)
	}
	return out
}
