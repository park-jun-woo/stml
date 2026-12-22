//ff:type feature=stml type=model
//ff:what Sitemap — sitemap.html(블록 목록)
package stml

// Sitemap is sitemap.html: one or more <nav data-sitemap> blocks.
type Sitemap struct {
	File   string
	Blocks []*SitemapBlock
}
