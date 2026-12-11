//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml09BareElement — 속성이 있어야만 뜻이 있는 요소(<template>, <slot>, <search>)가 그 속성 없이 쓰였는가
package stml

import "fmt"

// needs lists elements that mean something only with one attribute.
var needs = map[string]host{
	"template": {func(e *Element) bool { return e.Outcome != nil }, "data-outcome"},
	"slot":     {func(e *Element) bool { return e.Outlet }, "data-outlet"},
	"search":   {func(e *Element) bool { return e.SearchFor != nil }, "data-for"},
}

// stml09BareElement reports a <template> without data-outcome, a <slot>
// without data-outlet and a <search> without data-for: nothing would be
// generated for them.
func stml09BareElement(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		n, ok := needs[v.El.Tag]
		if ok && !n.ok(v.El) {
			out = append(out, finding{Pos: v.El.Pos, Message: fmt.Sprintf("<%s> without %s means nothing in STML", v.El.Tag, n.what), Advice: "Add " + n.what + " or use another element"})
		}
	}
	return out
}
