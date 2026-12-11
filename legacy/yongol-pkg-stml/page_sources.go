//ff:func feature=stml type=util control=iteration dimension=1
//ff:what pageSources — 페이지 모든 요소의 값 원천
package stml

// pageSources returns every value source written on p.
func pageSources(p *Page) []Source {
	var out []Source
	for _, el := range pageElements(p) {
		out = append(out, elementSources(el)...)
	}
	return out
}
