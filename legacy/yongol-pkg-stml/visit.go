//ff:type feature=stml type=model
//ff:what visit — 요소 하나를 방문할 때 받는 것(페이지 또는 레이아웃 파일, 요소, 바깥 요소들)
package stml

// visit is one element met by walkSite: the page it is on (nil in a
// layout), the element and its ancestors, outermost first.
type visit struct {
	Page *Page
	El   *Element
	Anc  []*Element
}
