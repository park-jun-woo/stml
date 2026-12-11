//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml02AttrHost — 속성이 자기가 놓일 수 있는 요소(hosts 표) 밖에 있는가
package stml

import "fmt"

// stml02AttrHost reports an attribute on an element it does not belong to
// (hosts): data-redirect without data-action, data-format without
// data-bind, data-options off a <select data-field>, ...
func stml02AttrHost(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		for _, a := range v.El.Attrs {
			h, ok := hosts[a.Name]
			if ok && !h.ok(v.El) {
				out = append(out, finding{Pos: a.Pos, Message: fmt.Sprintf("%s belongs on %s, not on <%s>", a.Name, h.what, v.El.Tag), Advice: "Move it, or add what it depends on (RULES.md \"어휘\")"})
			}
		}
	}
	return out
}
