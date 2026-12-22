//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleSitemapItem — 사이트맵 항목 꼴(페이지와 링크 둘 다, 페이지 없는 data-index·data-menu, 빈 항목)을 진단한다(STV-038)
package stml

// ruleSitemapItem reports misshaped sitemap items.
func ruleSitemapItem(f *facts) []finding {
	var out []finding
	for _, it := range sitemapItems(f.Site) {
		if msg := itemProblem(it); msg != "" {
			out = append(out, finding{it.Pos, msg, "An item is a page (data-page), an external link (<a href>) or a group (label and <ul>)"})
		}
	}
	return out
}
