//ff:func feature=stml type=util control=iteration dimension=1
//ff:what indexItems — 진입 블록들(entry true) 또는 다른 블록들의 data-index 항목들
package stml

// indexItems returns the data-index items of the data-entry blocks (entry
// true) or of the other blocks.
func indexItems(site *Site, entry bool) []*SitemapItem {
	var out []*SitemapItem
	for _, b := range sitemapBlocks(site) {
		if b.Entry == entry {
			out = append(out, indexOf(flatItems(b.Items))...)
		}
	}
	return out
}
