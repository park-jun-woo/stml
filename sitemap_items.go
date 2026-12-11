//ff:func feature=stml type=util control=iteration dimension=1
//ff:what sitemapItems — 사이트맵의 모든 항목(하위 항목까지), 문서 차례
package stml

// sitemapItems returns every item of the site's sitemap in document order.
func sitemapItems(site *Site) []*SitemapItem {
	var out []*SitemapItem
	for _, b := range sitemapBlocks(site) {
		out = append(out, flatItems(b.Items)...)
	}
	return out
}
