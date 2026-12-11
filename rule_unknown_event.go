//ff:func feature=contract type=rule control=sequence
//ff:what ruleUnknownEvent — 컴포넌트 data-out 이름이 계약 events에 없으면 진단한다(STV-055)
package stml

// ruleUnknownEvent reports component data-out names that are no event.
func ruleUnknownEvent(f *facts) []finding { return f.each(f.unknownEventAt) }
