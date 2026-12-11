//ff:func feature=stml type=rule control=sequence
//ff:what ruleInvalidates — data-invalidates가 사이트 어디에서도 fetch하지 않는 op를 가리키면 진단한다(STV-051)
package stml

// ruleInvalidates reports data-invalidates ops no element fetches.
func ruleInvalidates(f *facts) []finding { return f.each(f.invalidatesAt) }
