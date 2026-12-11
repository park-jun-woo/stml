//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml04LinkAndAction — 한 요소에 data-link와 data-action이 함께 있는가(누르면 이동인지 제출인지)
package stml

import "fmt"

// stml04LinkAndAction reports an element that both navigates (data-link)
// and submits (data-action): one click cannot do both.
func stml04LinkAndAction(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Link != nil && v.El.Action != nil {
			out = append(out, finding{Pos: v.El.Pos, Message: fmt.Sprintf("<%s> declares both data-link %q and data-action %q", v.El.Tag, v.El.Link.Name, v.El.Action.Name), Advice: "Split the link and the action into separate elements; to go somewhere after the action, use data-redirect"})
		}
	}
	return out
}
