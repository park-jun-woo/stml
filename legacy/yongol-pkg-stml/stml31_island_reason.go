//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml31IslandReason — 아일랜드가 STML로 표현하지 못한 이유(data-reason)를 적었는가(권고)
package stml

import "fmt"

// stml31IslandReason reports an island without data-reason: the reason an
// escape exists is what makes overuse of escapes visible.
func stml31IslandReason(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Component != nil && v.El.Reason == "" {
			out = append(out, finding{Pos: v.El.Component.Pos, Message: fmt.Sprintf("island %q does not say why STML cannot express it", v.El.Component.Name), Advice: "Add data-reason=\"…\" (e.g. external widget, PDF rendering)"})
		}
	}
	return out
}
