//ff:func feature=stml type=rule control=selection
//ff:what hostOK — 속성 하나가 이 요소에 올 수 있는지와 그 자리(문구용)
package stml

// hostOK reports whether el in s hosts the attribute name, and the host
// it takes for the message. Attributes without a fixed host are always ok.
func hostOK(s *scope, el *Element, name string) (bool, string) {
	switch name {
	case "data-in", "data-out":
		return el.Kind == KindFetch || el.Kind == KindAction || el.Kind == KindComponent, "a data-fetch, data-action or data-component element"
	case "data-invalidates", "data-redirect":
		return el.Kind == KindAction, "a data-action element"
	case "data-link":
		return el.Kind == KindComponent, "a data-component element"
	case "data-nav", "data-logout":
		return el.Kind == KindComponent && s.Layout != nil, "a data-component element in a layout"
	case "data-outlet":
		return el.Tag == "slot", "a <slot> in a layout"
	}
	return true, ""
}
