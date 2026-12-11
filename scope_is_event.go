//ff:func feature=stml type=accessor control=sequence
//ff:what scope.isEvent — 범위의 키 하나가 이벤트 키인지
package stml

// isEvent reports whether name is an event key of s.
func (s *scope) isEvent(name string) bool {
	k := s.Keys[name]
	return k != nil && k.event()
}
