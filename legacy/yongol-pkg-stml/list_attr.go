//ff:func feature=stml type=parser control=sequence
//ff:what listAttr — 이름 목록을 읽어 필드에 넣는 읽기 함수를 만든다
package stml

// listAttr returns the reader of an attribute holding a list of names
// separated by sep ("" for whitespace); set stores it.
func listAttr(sep string, valid func(string) bool, what string, set func(*Element, []Ref)) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		set(el, d.refs(a, sep, valid, what))
	}
}
