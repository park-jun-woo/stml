//ff:func feature=stml type=parser control=sequence
//ff:what refAttr — 이름 하나를 읽어 필드에 넣는 읽기 함수를 만든다
package stml

// refAttr returns the reader of an attribute holding one name of the given
// shape; set stores it.
func refAttr(valid func(string) bool, what string, set func(*Element, *Ref)) func(*decorator, *Element, Attr) {
	return func(d *decorator, el *Element, a Attr) {
		if r := d.ref(a, valid, what); r != nil {
			set(el, r)
		}
	}
}
