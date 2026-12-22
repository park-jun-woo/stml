//ff:func feature=stml type=util control=iteration dimension=1
//ff:what facts.eachKey — 모든 범위의 예약 키가 아닌 키에 검사 하나를 돌린다
package stml

// eachKey runs at on every non-reserved key of every scope.
func (f *facts) eachKey(at func(*scope, *keyInfo) []finding) []finding {
	var out []finding
	for _, s := range f.Scopes {
		out = append(out, s.eachKey(at)...)
	}
	return out
}
