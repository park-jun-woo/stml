//ff:func feature=stml type=util control=iteration dimension=1
//ff:what textOf — 요소 안 모든 글자를 문서 순서로 이은 것
package stml

// textOf returns all text inside el, in document order, joined with one
// space.
func textOf(el *Element) string {
	out := ""
	for _, c := range el.Children {
		if c.Element != nil {
			out = joinText(out, textOf(c.Element))
			continue
		}
		out = joinText(out, c.Text)
	}
	return out
}
