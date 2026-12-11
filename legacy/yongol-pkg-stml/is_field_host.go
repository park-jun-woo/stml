//ff:func feature=stml type=util control=sequence
//ff:what isFieldHost — data-field를 받을 수 있는 요소인가(입력 요소, fieldset, 아일랜드)
package stml

// isFieldHost reports whether el can carry data-field: an input control, a
// fieldset (nested object or repeated group) or an island that edits the
// field.
func isFieldHost(el *Element) bool {
	return el.Tag == "input" || el.Tag == "select" || el.Tag == "textarea" || el.Tag == "fieldset" || el.Component != nil
}
