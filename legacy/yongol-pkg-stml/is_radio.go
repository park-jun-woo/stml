//ff:func feature=stml type=util control=sequence
//ff:what isRadio — <input type="radio">인가
package stml

// isRadio reports whether el is a radio input: several share one
// data-field, one per choice.
func isRadio(el *Element) bool {
	a, ok := attrOf(el, "type")
	return el.Tag == "input" && ok && a.Value == "radio"
}
