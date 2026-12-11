//ff:func feature=stml type=util control=sequence
//ff:what sitemapNavs — 사이트맵의 블록 목록(사이트맵이 없으면 nil)
package stml

// sitemapNavs returns the <nav data-sitemap> blocks, or nil without a
// sitemap.
func sitemapNavs(site *Site) []*SitemapNav {
	if site.Sitemap == nil {
		return nil
	}
	return site.Sitemap.Navs
}
