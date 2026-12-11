//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleSitemapIndex — data-index가 진입 블록들·다른 블록들에서 하나 넘거나, 그 페이지 경로에 마디가 있으면 진단한다(STV-040)
package stml

import "slices"

// ruleSitemapIndex reports a second data-index among the data-entry
// blocks or among the other blocks, and an index page with route
// segments.
func ruleSitemapIndex(f *facts) []finding {
	entry, home := indexItems(f.Site, true), indexItems(f.Site, false)
	out := slices.Concat(extraIndex(entry), extraIndex(home))
	for _, it := range slices.Concat(entry, home) {
		out = append(out, f.indexSegments(it)...)
	}
	return out
}
