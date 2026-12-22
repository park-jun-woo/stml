//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what setIndex — 블록의 첫 data-index 페이지를 진입 첫 화면(data-entry) 또는 로그인 뒤 첫 화면으로(먼저 정한 것이 남는다)
package stml

// setIndex records the first data-index page of block b as the entry
// index (data-entry block) or the home index, unless one is set already.
func setIndex(site *Site, b *SitemapBlock) {
	target := &site.HomeIndex
	if b.Entry {
		target = &site.EntryIndex
	}
	for _, it := range flatItems(b.Items) {
		if it.Index && it.Page != "" && *target == "" {
			*target = it.Page
		}
	}
}
