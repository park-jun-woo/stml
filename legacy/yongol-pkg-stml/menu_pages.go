//ff:func feature=stml type=util control=iteration dimension=2
//ff:what menuPages — 사이트맵 메뉴가 그리는 페이지(필수 경로 마디가 있는 페이지는 메뉴에 못 오른다)
package stml

// menuPages returns the pages the sitemap menu links to: the page entries
// of menuItems whose page exists and whose route needs no value (a menu
// entry has no value to fill a required segment with). nil without a
// sitemap.
func menuPages(site *Site) []*Page {
	if site.Sitemap == nil {
		return nil
	}
	var out []*Page
	for _, nav := range site.Sitemap.Navs {
		for _, it := range menuItems(nav.Items, 1) {
			if p := itemPage(site, it); p != nil && len(requiredSegments(RouteSegments(RoutePath(p)))) == 0 {
				out = append(out, p)
			}
		}
	}
	return out
}
