//ff:func feature=stml type=util control=iteration dimension=1
//ff:what menuItems — 사이트맵 메뉴에 그려지는 항목(data-menu="false" 아래 가지 전체와 세 단계 아래는 뺀다)
package stml

// menuItems returns the entries of items the sitemap menu draws, depth
// first: an entry with data-menu="false" hides itself and its subtree, and
// the menu shows two levels (depth 1 is a top <li> of a block).
func menuItems(items []*SitemapItem, depth int) []*SitemapItem {
	var out []*SitemapItem
	for _, it := range items {
		if !it.Menu || depth > 2 {
			continue
		}
		out = append(out, it)
		out = append(out, menuItems(it.Children, depth+1)...)
	}
	return out
}
