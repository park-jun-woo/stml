//ff:func feature=stml type=util control=iteration dimension=1
//ff:what indexOf — 항목들 중 data-index인 것
package stml

// indexOf returns the items marked data-index.
func indexOf(items []*SitemapItem) []*SitemapItem {
	var out []*SitemapItem
	for _, it := range items {
		if it.Index {
			out = append(out, it)
		}
	}
	return out
}
