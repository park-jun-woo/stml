//ff:func feature=stml type=rule control=sequence
//ff:what ruleUnreadKey — 아무도 읽지 않는 응답 키를 알린다(STL-013)
package stml

// ruleUnreadKey reports response keys nothing reads.
func ruleUnreadKey(f *facts) []finding { return f.eachKey(unreadKeyAt) }
