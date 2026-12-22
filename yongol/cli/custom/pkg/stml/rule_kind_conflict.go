//ff:func feature=stml type=rule control=sequence
//ff:what ruleKindConflict — data-fetch·data-action·data-component 중 둘 이상을 가진 요소를 진단한다(STV-056)
package stml

// ruleKindConflict reports elements with more than one kind marker.
func ruleKindConflict(f *facts) []finding { return f.each(kindConflictAt) }
