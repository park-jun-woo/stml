//ff:func feature=stml type=util control=iteration dimension=1
//ff:what hasSitemapIndex — 사이트맵에 data-index 항목이 있는지
package stml

// hasSitemapIndex reports whether a sitemap entry carries data-index.
func hasSitemapIndex(site *Site) bool {
	for _, it := range sitemapItems(site) {
		if it.Index {
			return true
		}
	}
	return false
}
