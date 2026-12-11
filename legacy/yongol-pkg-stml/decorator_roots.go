//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.roots — 최상위 내용에서 요소를 읽어 모으고, 최상위 글자와 뿌리 개수를 진단한다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// roots reads every top-level element of a page or layout file and returns
// them. Text outside the root element is reported; so is a file without
// exactly one root element (a page is one screen, a layout one shell).
func (d *decorator) roots(file string, top []Child) []*Element {
	var els []*Element
	for _, c := range top {
		if c.Element == nil {
			d.report(c.Pos, CodeStructure, "text outside the root element", "Move the text inside the root element")
			continue
		}
		d.element(c.Element, Scope{})
		els = append(els, c.Element)
	}
	switch {
	case len(els) == 0:
		d.report(diagnostic.Pos{File: file}, CodeStructure, "the file has no root element", "A "+d.kind+" file holds one root element, e.g. <main>")
	case len(els) > 1:
		d.report(els[1].Pos, CodeStructure, "a second root element", "A "+d.kind+" file holds one root element; wrap the content in it")
	}
	return els
}
