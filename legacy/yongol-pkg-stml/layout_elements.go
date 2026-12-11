//ff:func feature=stml type=util control=sequence
//ff:what layoutElements — 레이아웃 하나의 모든 요소를 문서 순서로
package stml

// layoutElements returns every element of l in document order.
func layoutElements(l *Layout) []*Element {
	var out []*Element
	walkElements(l.Elements, nil, func(el *Element, _ []*Element) {
		out = append(out, el)
	})
	return out
}
