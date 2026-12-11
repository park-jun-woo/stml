//ff:func feature=stml type=util control=sequence
//ff:what pageElements — 페이지 하나의 모든 요소를 문서 순서로
package stml

// pageElements returns every element of p in document order.
func pageElements(p *Page) []*Element {
	var out []*Element
	walkElements(p.Elements, nil, func(el *Element, _ []*Element) {
		out = append(out, el)
	})
	return out
}
