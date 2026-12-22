//ff:func feature=stml type=util control=iteration dimension=1
//ff:what facts.eachUse — 모든 ctx 쓰임에 검사 하나를 돌린다
package stml

// eachUse runs at on every ctx use.
func (f *facts) eachUse(at func(keyUse) []finding) []finding {
	var out []finding
	for _, u := range f.Uses {
		out = append(out, at(u)...)
	}
	return out
}
