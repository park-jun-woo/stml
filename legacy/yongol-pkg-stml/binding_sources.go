//ff:func feature=stml type=util control=iteration dimension=1
//ff:what bindingSources — 짝 목록의 원천 쪽만
package stml

// bindingSources returns the from side of every binding.
func bindingSources(list []Binding) []Source {
	var out []Source
	for _, b := range list {
		out = append(out, b.From)
	}
	return out
}
