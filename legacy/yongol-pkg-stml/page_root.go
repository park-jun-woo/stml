//ff:func feature=stml type=accessor control=sequence
//ff:what Page.Root — 페이지의 뿌리 요소(페이지 수준 속성이 붙는 곳), 없으면 nil
package stml

// Root returns the page's root element, where the page-level attributes
// sit; nil for a page without elements.
func (p *Page) Root() *Element {
	if len(p.Elements) == 0 {
		return nil
	}
	return p.Elements[0]
}
