//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml03OutsideAction — 행동 안에만 의미가 있는 속성(data-field, on-error, on-success, outcome 등)이 data-action 밖에 있는가
package stml

import "fmt"

// stml03OutsideAction reports a request field, error or success message,
// outcome, confirmation input or island emit that sits outside every
// data-action: no request carries it and no result shows it.
func stml03OutsideAction(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Scope.Action != "" {
			continue
		}
		for _, name := range inActionAttrs {
			if a, ok := attrOf(v.El, name); ok {
				out = append(out, finding{Pos: a.Pos, Message: fmt.Sprintf("%s sits outside every data-action", name), Advice: "Put it inside the data-action element it belongs to"})
			}
		}
	}
	return out
}
