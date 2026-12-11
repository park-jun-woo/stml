//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what fileReader.readElement — HTML 요소 하나를 Element로 읽는다(태그, 종류, 속성, 자식; 글자는 진단)
package stml

// readElement reads n and its subtree into an Element under parent. The
// kind is decided first so the blocks can be checked against it.
func (r *fileReader) readElement(n *htmlNode, parent *Element) *Element {
	el := &Element{Tag: n.Tag, Pos: n.Pos, Attrs: n.Attrs, Parent: parent}
	r.elements = append(r.elements, el)
	r.checkTag(n)
	el.Kind, el.Name, el.NamePos = elementKind(n.Tag, n.Attrs)
	for _, a := range n.Attrs {
		r.readAttr(el, a)
	}
	for _, k := range n.Kids {
		r.readKid(el, k)
	}
	return el
}
