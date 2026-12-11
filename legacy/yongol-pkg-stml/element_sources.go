//ff:func feature=stml type=util control=iteration dimension=1
//ff:what elementSources — 요소의 모든 값 원천(파라미터, 짝 목록, data-match, 조건식 참조)
package stml

// elementSources returns every value source written on el: data-param-*,
// the mapping attributes, data-match and the references of its conditions.
func elementSources(el *Element) []Source {
	var out []Source
	for _, p := range el.Params {
		out = append(out, p.Source)
	}
	for _, list := range [][]Binding{el.LinkParams, el.RedirectParams, el.LinkQuery, el.Props} {
		out = append(out, bindingSources(list)...)
	}
	if el.Match != nil {
		out = append(out, *el.Match)
	}
	for _, g := range []*Guard{el.State, el.EnabledWhen, outcomeGuard(el)} {
		out = append(out, guardSources(g)...)
	}
	return out
}
