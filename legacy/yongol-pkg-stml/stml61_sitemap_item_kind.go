//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml61SitemapItemKind — 사이트맵 항목 종류와 속성이 맞는가(페이지와 외부 링크 동시, 페이지 아닌 항목의 crumb·index·menu)
package stml

// stml61SitemapItemKind reports an entry that is both a page and an
// external link, and page-only attributes (data-crumb-field, data-index,
// data-menu) on a group label or external link (legacy TM-39, TM-42).
func stml61SitemapItemKind(site *Site) []finding {
	var out []finding
	for _, it := range sitemapItems(site) {
		if it.Page != nil && it.Href != nil {
			out = append(out, finding{Pos: it.Href.Pos, Message: "an entry with both data-page and an <a href>", Advice: "A page of this site uses data-page; an external URL uses <a href>; pick one"})
		}
		if it.Page == nil {
			out = append(out, pageOnlyAttrs(it)...)
		}
	}
	return out
}
