//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml25RadioValue — 라디오 입력에 value(선택지 값)가 있는가
package stml

// stml25RadioValue reports a radio input without value: the choice it
// stands for is undecided.
func stml25RadioValue(site *Site) []finding {
	var out []finding
	for _, v := range walkSite(site) {
		if _, ok := attrOf(v.El, "value"); isRadio(v.El) && !ok {
			out = append(out, finding{Pos: v.El.Pos, Message: "a radio input without value", Advice: "Write the choice: value=\"<enum value>\""})
		}
	}
	return out
}
