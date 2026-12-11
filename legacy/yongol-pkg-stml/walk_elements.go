//ff:func feature=stml type=util control=iteration dimension=1
//ff:what walkElements — 요소 트리를 문서 순서로 돌며 바깥 요소 목록과 함께 fn을 부른다
package stml

import "slices"

// walkElements calls fn for every element of els and below, in document
// order, with the ancestors of each (outermost first).
func walkElements(els []*Element, anc []*Element, fn func(el *Element, anc []*Element)) {
	for _, el := range els {
		fn(el, anc)
		walkElements(childElements(el), append(slices.Clone(anc), el), fn)
	}
}
