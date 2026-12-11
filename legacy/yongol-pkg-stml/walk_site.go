//ff:func feature=stml type=util control=iteration dimension=1
//ff:what walkSite — 모든 페이지와 레이아웃의 요소를 차례로 방문한다
package stml

// walkSite returns every element of every page, then of every layout, in
// file and document order.
func walkSite(site *Site) []visit {
	var out []visit
	for _, p := range site.Pages {
		walkElements(p.Elements, nil, func(el *Element, anc []*Element) {
			out = append(out, visit{Page: p, El: el, Anc: anc})
		})
	}
	for _, l := range site.Layouts {
		walkElements(l.Elements, nil, func(el *Element, anc []*Element) {
			out = append(out, visit{El: el, Anc: anc})
		})
	}
	return out
}
