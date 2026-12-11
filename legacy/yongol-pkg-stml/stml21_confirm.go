//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml21Confirm — 확인 선언의 모양(행동의 문구, 대화상자 값·위치, type-match의 data-match·입력 하나, action당 확인 하나)
package stml

import "fmt"

// stml21Confirm reports a confirmation that cannot be shown as declared:
// see confirmShape for one declaration; an action with more than one
// confirmation is reported too.
func stml21Confirm(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if v.El.Confirm != nil {
			out = append(out, confirmShape(v.El)...)
		}
	}
	for _, v := range pageActions(site) {
		n := 0
		for _, el := range actionParts(v.El) {
			if el.Confirm == nil {
				continue
			}
			if n++; n > 1 {
				out = append(out, finding{Pos: el.Confirm.Pos, Message: fmt.Sprintf("a second confirmation for action %q", v.El.Action.Name), Advice: "Keep one: a message on the action, or one <dialog data-confirm>"})
			}
		}
	}
	return out
}
