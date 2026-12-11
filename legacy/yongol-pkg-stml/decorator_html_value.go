//ff:func feature=stml type=parser control=selection
//ff:what decorator.htmlValue — 허용된 HTML 속성 중 값이 정해진 것(class 컴포넌트 클래스, input type, button type)을 읽고 확인한다
package stml

import "fmt"

// htmlValue reads class (component classes) and checks the allowed HTML
// attributes whose value is a closed set: <input type> (the widget) and
// <button type>.
func (d *decorator) htmlValue(el *Element, a Attr) {
	switch {
	case a.Name == "class":
		d.classes(el, a)
	case el.Tag == "input" && a.Name == "type" && !inputTypes[a.Value]:
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("input type %q is not an STML widget", a.Value), "Use one of the types in RULES.md \"입력 위젯\"")
	case el.Tag == "button" && a.Name == "type" && a.Value != "submit" && a.Value != "button":
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("button type %q is not read", a.Value), `Use type="submit" (submits the enclosing action) or type="button"`)
	}
}
