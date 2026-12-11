//ff:func feature=stml type=util control=selection
//ff:what htmlAttrAdvice — 허용하지 않는 HTML 속성을 어디로 옮길지 알려 주는 조언
package stml

import "strings"

// htmlAttrAdvice says where the decision an unsupported HTML attribute
// tried to make belongs.
func htmlAttrAdvice(name string) string {
	switch {
	case name == "style":
		return "Look is decided in style.css: name a component class of its @layer components with class=\"…\""
	case name == "id" || name == "for" || strings.HasPrefix(name, "aria-"):
		return "DOM ids and accessibility wiring are implementation: wrap the input in its <label> instead"
	case strings.HasPrefix(name, "on"):
		return "Event handlers are implementation: declare behavior with data-action, data-link or an island"
	case name == "required" || name == "min" || name == "max" || name == "minlength" || name == "maxlength" || name == "pattern" || name == "step":
		return "Input constraints come from the OpenAPI request schema; declare them there"
	default:
		return "Remove it; see RULES.md \"허용 속성\" for what STML reads"
	}
}
