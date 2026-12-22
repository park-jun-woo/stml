//ff:func feature=stml type=util control=iteration dimension=1
//ff:what flatItems — 사이트맵 항목과 그 하위 항목 전부를 문서 순서로 편다
package stml

// flatItems returns items and all their descendants in document order.
func flatItems(items []*SitemapItem) []*SitemapItem {
	var out []*SitemapItem
	for _, it := range items {
		out = append(out, it)
		out = append(out, flatItems(it.Children)...)
	}
	return out
}
