//ff:func feature=stml type=util control=sequence
//ff:what attrValue — 속성 값(없으면 "")
package stml

// attrValue returns the value of the attribute named name, "" when absent.
func attrValue(attrs []Attr, name string) string {
	a, _ := attrOf(attrs, name)
	return a.Value
}
