//ff:func feature=stml type=util control=sequence
//ff:what treeBuilder.append — 내용 한 칸을 가장 안쪽 열린 요소(없으면 최상위)에 붙인다
package stml

// append adds k to the innermost open element, or to the top level.
func (b *treeBuilder) append(k htmlKid) {
	if len(b.stack) == 0 {
		b.top = append(b.top, k)
		return
	}
	open := b.stack[len(b.stack)-1]
	open.Kids = append(open.Kids, k)
}
