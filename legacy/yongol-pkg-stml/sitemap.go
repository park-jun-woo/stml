//ff:type feature=stml type=model
//ff:what Sitemap — sitemap.html 하나(파일과 <nav data-sitemap> 블록 목록)
package stml

// Sitemap is the parsed frontend/sitemap.html: the page tree that menus,
// breadcrumbs and reachability are derived from.
type Sitemap struct {
	File string
	Navs []*SitemapNav // document order
}
