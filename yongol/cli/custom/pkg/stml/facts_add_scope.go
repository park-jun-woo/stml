//ff:func feature=stml type=util control=iteration dimension=1
//ff:what facts.addScope — 범위 하나와 그 요소들의 ctx 쓰임을 더한다
package stml

// addScope adds s and the ctx uses of its elements.
func (f *facts) addScope(s *scope) {
	s.Keys = map[string]*keyInfo{}
	f.Scopes = append(f.Scopes, s)
	for _, el := range s.Elements {
		f.addElement(s, el)
	}
}
