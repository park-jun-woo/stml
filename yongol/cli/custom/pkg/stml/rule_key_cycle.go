//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleKeyCycle — 이벤트 키를 지나지 않고 도는 키 사슬을 진단한다(STV-050)
package stml

// ruleKeyCycle reports key chains that feed themselves without a user
// event in between.
func ruleKeyCycle(f *facts) []finding {
	var out []finding
	for _, s := range f.Scopes {
		out = append(out, cyclesAt(s)...)
	}
	return out
}
