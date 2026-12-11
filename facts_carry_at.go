//ff:func feature=stml type=rule control=sequence
//ff:what facts.carryAt — carry 쓰임 하나가 규칙을 어기는지
package stml

// carryAt reports u when it is a carry field use that breaks the carry
// rule. The whole key ctx["carry"] is ruleWritePath's and
// ruleReservedRead's.
func (f *facts) carryAt(u keyUse) []finding {
	if u.Ref.Path[0] != KeyCarry || len(u.Ref.Path) != 2 {
		return nil
	}
	if msg := f.carryProblem(u); msg != "" {
		return []finding{{u.Ref.Pos, msg, `An action with data-redirect="<page>" writes ctx["carry"]["name"] in its data-out; the target page reads it`}}
	}
	return nil
}
