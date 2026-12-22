//ff:func feature=stml type=rule control=sequence
//ff:what ruleSharedKey — 응답 키를 둘 이상이 쓰면 진단한다(STV-047)
package stml

// ruleSharedKey reports response keys written by more than one element.
func ruleSharedKey(f *facts) []finding { return f.eachKey(sharedKeyAt) }
