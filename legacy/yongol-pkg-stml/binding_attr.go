//ff:func feature=stml type=parser control=sequence
//ff:what bindingAttr — 짝 목록을 읽어 필드에 넣는 읽기 함수를 만든다
package stml

// bindingAttr returns the reader of a mapping attribute of spec; set stores
// the items.
func bindingAttr(spec bindingSpec, set func(*Element, []Binding)) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		set(el, d.bindings(a, spec))
	}
}
