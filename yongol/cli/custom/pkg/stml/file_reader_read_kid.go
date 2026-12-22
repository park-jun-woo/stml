//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readKid — 내용 한 칸: 자식 요소는 읽어 붙이고, 글자는 진단한다
package stml

import "fmt"

// readKid reads one item of el's content: a child element, or text, which
// pages and layouts do not have.
func (r *fileReader) readKid(el *Element, k htmlKid) {
	if k.Node != nil {
		el.Children = append(el.Children, r.readElement(k.Node, el))
		return
	}
	r.report(k.Pos, CodeText, fmt.Sprintf("text %q in <%s>: pages and layouts hold no text", k.Text, el.Tag), `Words are drawn by components; pass fixed text as a data-in literal, e.g. data-in='{title: "Posts"}'`)
}
