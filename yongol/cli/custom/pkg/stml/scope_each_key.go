//ff:func feature=stml type=util control=iteration dimension=1
//ff:what scope.eachKey — 범위의 예약 키가 아닌 키마다 검사 하나를 돌린다(처음 쓰인 차례)
package stml

// eachKey runs at on every non-reserved key of s.
func (s *scope) eachKey(at func(*scope, *keyInfo) []finding) []finding {
	var out []finding
	for _, name := range s.Order {
		out = append(out, at(s, s.Keys[name])...)
	}
	return out
}
