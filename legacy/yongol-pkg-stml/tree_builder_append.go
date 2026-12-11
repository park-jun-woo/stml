//ff:func feature=stml type=util control=sequence
//ff:what treeBuilder.append — 내용 한 칸을 가장 안쪽 열린 요소(없으면 최상위)에 붙인다
package stml

// append adds c to the innermost open element, or to the top level.
func (b *treeBuilder) append(c Child) {
	if len(b.stack) == 0 {
		b.top = append(b.top, c)
		return
	}
	open := b.stack[len(b.stack)-1]
	open.Children = append(open.Children, c)
}
