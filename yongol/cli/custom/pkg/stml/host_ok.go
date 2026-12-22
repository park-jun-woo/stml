//ff:func feature=stml type=rule control=selection
//ff:what hostOK — 속성 하나가 이 요소에 올 수 있는지와 그 자리(문구용)
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// hostOK reports whether el in s hosts the attribute name, and the host
// it takes for the message. Attributes without a fixed host are always ok.
func hostOK(s *scope, el *Element, name string) (bool, string) {
	if !judge(policy.CheckingSTV002, map[string]any{
		"attr": name, "kind": kindName(el.Kind), "tag": el.Tag, "layout": s.Layout != nil,
	}) {
		return true, ""
	}
	switch name {
	case "data-in", "data-out":
		return false, "a data-fetch, data-action or data-component element"
	case "data-invalidates", "data-redirect":
		return false, "a data-action element"
	case "data-link":
		return false, "a data-component element"
	case "data-nav", "data-logout":
		return false, "a data-component element in a layout"
	case "data-outlet":
		return false, "a <slot> in a layout"
	}
	return false, "a compatible element"
}
