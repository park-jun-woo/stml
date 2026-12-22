//ff:func feature=stml type=rule control=sequence
//ff:what ruleActionTrigger — action마다 이벤트 키를 정확히 하나 읽는지 본다(맨 data-in은 계약상 object인 이벤트 키; STV-049)
package stml

// ruleActionTrigger reports actions that do not read exactly one event
// key, a bare action data-in that names no event key, and one that names
// an event its contract does not declare as an object.
func ruleActionTrigger(f *facts) []finding {
	return append(f.each(actionTriggerAt), f.each(f.bodyEventAt)...)
}
