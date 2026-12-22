//ff:func feature=stml type=util control=sequence
//ff:what sitemapBlocks — 사이트맵 블록들(사이트맵이 없으면 없음)
package stml

// sitemapBlocks returns the blocks of the site's sitemap, none without one.
func sitemapBlocks(site *Site) []*SitemapBlock {
	if site.Sitemap == nil {
		return nil
	}
	return site.Sitemap.Blocks
}
