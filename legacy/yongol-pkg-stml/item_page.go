//ff:func feature=stml type=util control=sequence
//ff:what itemPage — 사이트맵 항목의 data-page가 가리키는 페이지(없으면 nil)
package stml

// itemPage returns the page a sitemap entry's data-page names, or nil for
// a group, an external link or an unknown page.
func itemPage(site *Site, it *SitemapItem) *Page {
	if it.Page == nil {
		return nil
	}
	return site.Page(it.Page.Name)
}
