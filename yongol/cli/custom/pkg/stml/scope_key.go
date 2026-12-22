//ff:func feature=stml type=accessor control=sequence
//ff:what scope.key — 범위의 키 하나(처음이면 만든다)
package stml

// key returns the key named name, adding it on first use.
func (s *scope) key(name string) *keyInfo {
	if k := s.Keys[name]; k != nil {
		return k
	}
	k := &keyInfo{Name: name}
	s.Keys[name] = k
	s.Order = append(s.Order, name)
	return k
}
