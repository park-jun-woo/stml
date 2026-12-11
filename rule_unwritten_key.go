//ff:func feature=stml type=rule control=sequence
//ff:what ruleUnwrittenKey — 같은 페이지(레이아웃)에서 아무 요소도 쓰지 않는 키를 읽으면 진단한다(STV-044)
package stml

// ruleUnwrittenKey reports reads of a non-reserved key no element of the
// scope writes.
func ruleUnwrittenKey(f *facts) []finding { return f.eachUse(unwrittenAt) }
