//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what outcomeDefaults — 결과 분기가 있는 action의 "*" 분기 개수(없음·둘 이상)와 action 자체 data-redirect 겹침을 진단한다
package stml

// outcomeDefaults reports, for an action act with outcome branches, a
// missing "*" branch, every "*" branch after the first, and a data-redirect
// on act itself (the same decision made twice).
func outcomeDefaults(act *Element, defaults []*Element) []finding {
	var out []finding
	if len(defaults) == 0 {
		out = append(out, finding{Pos: act.Pos, Message: "the outcome branches have no \"*\" branch, so some responses go nowhere", Advice: "Add <template data-outcome=\"*\" data-redirect=\"…\">"})
	}
	for _, el := range defaults[min(1, len(defaults)):] {
		out = append(out, finding{Pos: el.Pos, Message: "a second \"*\" outcome branch", Advice: "Keep one"})
	}
	if act.Redirect != nil {
		out = append(out, finding{Pos: act.Redirect.Pos, Message: "data-redirect on an action that also has outcome branches", Advice: "Move it into the \"*\" outcome branch"})
	}
	return out
}
