//ff:func feature=stml type=util control=iteration dimension=1
//ff:what attrOf — 요소에 적힌 그 이름의 속성(없으면 false)
package stml

// attrOf returns the attribute name of el as written.
func attrOf(el *Element, name string) (Attr, bool) {
	for _, a := range el.Attrs {
		if a.Name == name {
			return a, true
		}
	}
	return Attr{}, false
}
