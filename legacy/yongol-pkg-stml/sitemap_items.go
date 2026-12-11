//ff:func feature=stml type=util control=iteration dimension=1
//ff:what sitemapItems — 사이트맵의 모든 항목(블록 순서, 깊이 우선)
package stml

// sitemapItems returns every sitemap entry, depth first in document
// order; nil without a sitemap.
func sitemapItems(site *Site) []*SitemapItem {
	if site.Sitemap == nil {
		return nil
	}
	var out []*SitemapItem
	for _, nav := range site.Sitemap.Navs {
		out = append(out, flattenItems(nav.Items)...)
	}
	return out
}
