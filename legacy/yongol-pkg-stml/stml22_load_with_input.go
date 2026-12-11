//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml22LoadWithInput — 진입 시 실행(data-trigger="load") action에 사용자 입력(data-field)이 있는가
package stml

import "fmt"

// stml22LoadWithInput reports an input of an action that runs when the
// page opens: nobody can fill it before the request is sent.
func stml22LoadWithInput(site *Site) []finding {
	var out []finding
	for _, v := range pageActions(site) {
		if v.El.Trigger == nil {
			continue
		}
		for _, el := range actionParts(v.El) {
			if el.Field != nil {
				out = append(out, finding{Pos: el.Field.Pos, Message: fmt.Sprintf("action %q runs on page load, so data-field %q is never filled", v.El.Action.Name, el.Field.Name), Advice: "Take the value from data-param-* (query.*, route.*) or drop data-trigger"})
			}
		}
	}
	return out
}
