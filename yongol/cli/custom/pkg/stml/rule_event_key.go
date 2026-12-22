//ff:func feature=stml type=rule control=sequence
//ff:what ruleEventKey — 이벤트 키는 쓰는 컴포넌트 하나, 읽는 action 하나여야 한다(STV-048)
package stml

// ruleEventKey reports event keys without exactly one writing component
// and exactly one reading action.
func ruleEventKey(f *facts) []finding { return f.eachKey(eventKeyAt) }
