//ff:func feature=stml type=util control=iteration dimension=1
//ff:what scope.each — 범위의 모든 요소에 검사 하나를 돌린다
package stml

// each runs at on every element of s.
func (s *scope) each(at func(*scope, *Element) []finding) []finding {
	var out []finding
	for _, el := range s.Elements {
		out = append(out, at(s, el)...)
	}
	return out
}
