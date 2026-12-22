//ff:func feature=stml type=parser control=sequence
//ff:what treeBuilder.open — 시작 태그로 요소를 만들어 붙이고, 빈 요소가 아니면 연다
package stml

// open adds the element of a start tag. A void HTML element (input, img,
// br, ...) and a self-closing tag ("<x/>") are complete; any other element
// stays open until its end tag. Whether the tag is allowed is decided by
// the reader of the file kind.
func (b *treeBuilder) open(tag string, raw []byte, off int, selfClosing bool) {
	n := &htmlNode{Tag: tag, Pos: b.pos(off)}
	n.Attrs = b.attrs(raw, off)
	b.append(htmlKid{Node: n, Pos: n.Pos})
	if selfClosing || voidTags[tag] {
		return
	}
	b.stack = append(b.stack, n)
}
