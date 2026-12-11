//ff:func feature=stml type=util control=iteration dimension=1
//ff:what flattenItems — 사이트맵 항목 트리를 깊이 우선으로 편다
package stml

// flattenItems returns items and all their descendants, depth first.
func flattenItems(items []*SitemapItem) []*SitemapItem {
	var out []*SitemapItem
	for _, it := range items {
		out = append(out, it)
		out = append(out, flattenItems(it.Children)...)
	}
	return out
}
