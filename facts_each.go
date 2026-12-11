//ff:func feature=stml type=util control=iteration dimension=1
//ff:what facts.each — 모든 범위의 모든 요소에 검사 하나를 돌려 찾은 것을 모은다
package stml

// each runs at on every element of every scope.
func (f *facts) each(at func(*scope, *Element) []finding) []finding {
	var out []finding
	for _, s := range f.Scopes {
		out = append(out, s.each(at)...)
	}
	return out
}
