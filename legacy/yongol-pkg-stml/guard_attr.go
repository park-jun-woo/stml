//ff:func feature=stml type=parser control=sequence
//ff:what guardAttr — 조건식을 읽어 필드에 넣는 읽기 함수를 만든다
package stml

// guardAttr returns the reader of a condition attribute; set stores it.
func guardAttr(set func(*Element, *Guard)) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		set(el, d.guard(a))
	}
}
