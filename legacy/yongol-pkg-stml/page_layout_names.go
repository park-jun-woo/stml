//ff:func feature=stml type=util control=iteration dimension=2
//ff:what pageLayoutNames — 페이지마다 스스로 정한 레이아웃(뿌리 data-layout, 없으면 사이트맵 블록의 data-layout)
package stml

// pageLayoutNames maps each page to the layout it names itself: the
// data-layout of its root, else the data-layout of the sitemap block that
// lists it. A page naming none is left out: it renders in the manifest's
// frontend.defaultLayout, which this package does not read.
func pageLayoutNames(site *Site) map[*Page]string {
	out := map[*Page]string{}
	for _, nav := range sitemapNavs(site) {
		for _, it := range flattenItems(nav.Items) {
			if p := itemPage(site, it); p != nil && nav.Layout != nil {
				out[p] = nav.Layout.Name
			}
		}
	}
	for _, p := range site.Pages {
		if r := p.Root(); r != nil && r.Layout != nil {
			out[p] = r.Layout.Name
		}
	}
	return out
}
