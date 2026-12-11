//ff:func feature=stml type=parser control=sequence
//ff:what markAttr — 값 없는 표시 속성을 읽어 필드를 켜는 읽기 함수를 만든다
package stml

// markAttr returns the reader of a valueless attribute; set records it.
func markAttr(set func(*Element)) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		if d.marker(a) {
			set(el)
		}
	}
}
