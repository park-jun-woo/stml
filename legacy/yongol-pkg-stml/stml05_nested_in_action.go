//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml05NestedInAction — data-action 안에 다른 data-action이나 data-fetch가 있는가
package stml

import "fmt"

// stml05NestedInAction reports a data-action or data-fetch inside a
// data-action: a form submits one request body, and a fetch inside it has
// no place in that body (choices of a select come from data-options).
func stml05NestedInAction(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Scope.Action == "" {
			continue
		}
		if v.El.Action != nil {
			out = append(out, finding{Pos: v.El.Action.Pos, Message: fmt.Sprintf("data-action %q sits inside data-action %q", v.El.Action.Name, v.El.Scope.Action), Advice: "Make them sibling elements: each action submits its own request"})
		}
		if v.El.Fetch != nil {
			out = append(out, finding{Pos: v.El.Fetch.Pos, Message: fmt.Sprintf("data-fetch %q sits inside data-action %q", v.El.Fetch.Name, v.El.Scope.Action), Advice: "Move the fetch out of the form; for the choices of a select use data-options, for initial values data-prefill"})
		}
	}
	return out
}
