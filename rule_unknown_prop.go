//ff:func feature=contract type=rule control=sequence
//ff:what ruleUnknownProp — 컴포넌트 data-in 이름이 계약 props에 없으면 진단한다(STV-053)
package stml

// ruleUnknownProp reports component data-in names that are no prop.
func ruleUnknownProp(f *facts) []finding { return f.each(f.unknownPropAt) }
