//ff:func feature=stml type=util control=iteration dimension=2
//ff:what reachRoots — 사이트맵만으로 아는 도달 뿌리(색인, data-entry 블록, "/" 경로, 메뉴, 동적 그룹 링크, 레이아웃의 이동)
package stml

// reachRoots returns the pages a user reaches without following a page:
// the data-index page, every page of a data-entry block, pages routed at
// "/", pages the sitemap menu draws, dynamic group link targets and the
// targets layouts navigate to (a layout wraps every page). The manifest's
// frontend.index is a cross root this package does not read.
func reachRoots(site *Site) []*Page {
	out := menuPages(site)
	for _, nav := range sitemapNavs(site) {
		for _, it := range flattenItems(nav.Items) {
			if p := itemPage(site, it); p != nil && (it.Index || nav.Entry) {
				out = append(out, p)
			}
			if it.Group != nil && it.Group.Link != nil {
				out = append(out, targetPages(site, it.Group.Link.Name)...)
			}
		}
	}
	for _, p := range site.Pages {
		if RoutePath(p) == "/" {
			out = append(out, p)
		}
	}
	for _, v := range walkSite(site) {
		if v.Page == nil {
			for _, t := range elementTargets(v.El) {
				out = append(out, targetPages(site, t)...)
			}
		}
	}
	return out
}
