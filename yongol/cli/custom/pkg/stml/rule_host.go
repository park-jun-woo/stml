//ff:func feature=stml type=rule control=sequence
//ff:what ruleHost — 속성이 자기 자리(요소 종류)가 아닌 요소에 있으면 진단한다(STV-002)
package stml

// ruleHost reports attributes on an element that is not their host.
func ruleHost(f *facts) []finding { return f.each(hostAt) }
