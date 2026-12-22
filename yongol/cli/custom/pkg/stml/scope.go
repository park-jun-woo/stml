//ff:type feature=stml type=model
//ff:what scope — ctx 하나의 범위(페이지 하나 또는 레이아웃 하나): 요소와 예약 키가 아닌 키들
package stml

// scope is one ctx: a page or a layout, with its elements and the
// non-reserved keys they read and write.
type scope struct {
	Page     *Page   // nil for a layout
	Layout   *Layout // nil for a page
	Elements []*Element
	Keys     map[string]*keyInfo // non-reserved keys by name
	Order    []string            // key names in first-use order
}
