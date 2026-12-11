//ff:func feature=stml type=rule control=sequence
//ff:what outcomeShape — 결과 분기 하나가 data-redirect를 갖는지 보고 "*" 분기를 모은다
package stml

// outcomeShape checks one outcome template el and collects it into
// defaults when it is the "*" branch.
func outcomeShape(el *Element, defaults *[]*Element) []finding {
	if el.Outcome.Default {
		*defaults = append(*defaults, el)
	}
	if el.Redirect != nil {
		return nil
	}
	return []finding{{Pos: el.Pos, Message: "an outcome branch has no data-redirect", Advice: "Say where this result goes with data-redirect"}}
}
