//ff:func feature=stml type=util control=iteration dimension=1
//ff:what attrOf — 속성 목록에서 이름이 같은 속성(없으면 false)
package stml

// attrOf returns the attribute named name, if written.
func attrOf(attrs []Attr, name string) (Attr, bool) {
	for _, a := range attrs {
		if a.Name == name {
			return a, true
		}
	}
	return Attr{}, false
}
