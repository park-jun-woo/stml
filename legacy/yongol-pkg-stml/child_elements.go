//ff:func feature=stml type=util control=iteration dimension=1
//ff:what childElements — 요소의 자식 요소만 문서 순서로
package stml

// childElements returns el's child elements in document order.
func childElements(el *Element) []*Element {
	var out []*Element
	for _, c := range el.Children {
		if c.Element != nil {
			out = append(out, c.Element)
		}
	}
	return out
}
