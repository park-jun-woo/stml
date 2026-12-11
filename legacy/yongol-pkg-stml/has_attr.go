//ff:func feature=stml type=util control=iteration dimension=1
//ff:what hasAttr — 요소에 그 이름의 속성이 적혀 있는가
package stml

// hasAttr reports whether el carries the attribute name.
func hasAttr(el *Element, name string) bool {
	for _, a := range el.Attrs {
		if a.Name == name {
			return true
		}
	}
	return false
}
