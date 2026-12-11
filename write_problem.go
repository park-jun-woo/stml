//ff:func feature=stml type=rule control=selection
//ff:what writeProblem — 쓰기 하나가 안 되는 까닭(예약 키 맨 키, 읽기 전용 예약 키, query는 컴포넌트만, session은 action만, 두 단 쓰기), 되면 ""
package stml

import "fmt"

// writeProblem says why the write u is not allowed; "" when it is. Writes
// to carry are checked by ruleCarry.
func writeProblem(u keyUse) string {
	name, path := u.Ref.Path[0], refText(u.Ref)
	reserved := reservedKeys[name]
	switch {
	case !reserved && len(u.Ref.Path) == 2:
		return fmt.Sprintf("data-out writes %s: a write names one key, ctx[%q]", path, name)
	case !reserved || name == KeyCarry:
		return ""
	case len(u.Ref.Path) == 1:
		return fmt.Sprintf("data-out writes the whole reserved key %s: write one field, ctx[%q][\"name\"]", path, name)
	case name == KeyQuery && u.El.Kind != KindComponent:
		return fmt.Sprintf("%s is written by a component event only (it changes the URL query)", path)
	case name == KeySession && u.El.Kind != KindAction:
		return fmt.Sprintf("%s is written by an action's data-out only (it stores the sign-in tokens)", path)
	case name == KeyRoute || name == KeyCurrentClaim || name == KeyEnv:
		return fmt.Sprintf("ctx[%q] is read-only", name)
	}
	return ""
}
