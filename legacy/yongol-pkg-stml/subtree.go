//ff:func feature=stml type=util control=sequence
//ff:what subtree — 요소 자신과 그 아래 모든 요소(문서 순서)
package stml

// subtree returns el and every element below it, in document order.
func subtree(el *Element) []*Element {
	var out []*Element
	walkElements([]*Element{el}, nil, func(e *Element, _ []*Element) {
		out = append(out, e)
	})
	return out
}
