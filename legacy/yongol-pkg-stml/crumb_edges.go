//ff:func feature=stml type=util control=iteration dimension=1
//ff:what crumbEdges — 사이트맵 항목의 페이지에서 윗단계 페이지들로 가는 경로 표시줄 간선을 채운다
package stml

// crumbEdges adds, for every page entry under items, an edge to each page
// above it (above holds them, outermost first): the breadcrumb links up.
func crumbEdges(site *Site, items []*SitemapItem, above []*Page, out map[*Page][]*Page) {
	for _, it := range items {
		next := above
		if p := itemPage(site, it); p != nil {
			out[p] = append(out[p], above...)
			next = append(append([]*Page(nil), above...), p)
		}
		crumbEdges(site, it.Children, next, out)
	}
}
