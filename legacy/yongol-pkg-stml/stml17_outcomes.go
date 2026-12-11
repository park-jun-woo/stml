//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml17Outcomes — 결과별 분기가 있는 action에 "*" 분기가 꼭 하나 있고, 분기마다 data-redirect가 있으며, action 자체 data-redirect와 겹치지 않는가
package stml

// stml17Outcomes reports the outcome branches of an action that leave a
// response with nowhere to go or decide it twice: no "*" branch, more than
// one, a branch without data-redirect, or a data-redirect on the action
// element as well.
func stml17Outcomes(site *Site) []finding {
	var out []finding
	for _, v := range pageActions(site) {
		var defaults []*Element
		var seen bool
		for _, el := range actionParts(v.El) {
			if el.Outcome != nil {
				seen = true
				out = append(out, outcomeShape(el, &defaults)...)
			}
		}
		if seen {
			out = append(out, outcomeDefaults(v.El, defaults)...)
		}
	}
	return out
}
