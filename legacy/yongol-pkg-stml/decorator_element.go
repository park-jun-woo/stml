//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.element — 요소의 속성을 읽고 데이터 맥락을 채운 뒤 자식으로 내려간다
package stml

// element reads every attribute of el, records the scope it sits in, and
// descends with the scope its own declarations open.
func (d *decorator) element(el *Element, s Scope) {
	el.Scope = s
	for _, a := range el.Attrs {
		d.attr(el, a)
	}
	inner := innerScope(el, s)
	for _, c := range el.Children {
		if c.Element != nil {
			d.element(c.Element, inner)
		}
	}
}
