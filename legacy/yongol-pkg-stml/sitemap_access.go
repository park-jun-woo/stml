//ff:func feature=stml type=util control=iteration dimension=1
//ff:what sitemapAccess — 사이트맵이 각 페이지에 주는 접근 선언(항목 > 상위 항목 > 블록 순으로 물려받음)
package stml

// sitemapAccess returns, per page name, the data-access the sitemap gives
// it: its own entry's, else the nearest ancestor entry's, else its block's.
func sitemapAccess(site *Site) map[string]*Access {
	out := map[string]*Access{}
	if site.Sitemap == nil {
		return out
	}
	for _, nav := range site.Sitemap.Navs {
		inheritAccess(nav.Items, nav.Access, out)
	}
	return out
}
