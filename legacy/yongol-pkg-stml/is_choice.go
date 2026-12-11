//ff:func feature=stml type=util control=sequence
//ff:what isChoice — 선택지 하나를 뜻하는 입력(라디오, value 있는 체크박스)인가
package stml

// isChoice reports whether el is one choice of a group sharing a
// data-field: a radio input, or a checkbox with a value (an array field
// such as roles).
func isChoice(el *Element) bool {
	_, hasValue := attrOf(el, "value")
	a, ok := attrOf(el, "type")
	return el.Tag == "input" && ok && (a.Value == "radio" || a.Value == "checkbox" && hasValue)
}
