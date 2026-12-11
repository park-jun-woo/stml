//ff:func feature=stml type=util control=iteration dimension=1
//ff:what groupMissing — 동적 메뉴 그룹에 빠진 어휘 이름들
package stml

// groupMissing returns the names of the dynamic group attributes g lacks.
func groupMissing(g *SitemapGroup) []string {
	var out []string
	have := map[string]bool{"data-fetch": g.Fetch != nil, "data-each": g.Each != nil, "data-link": g.Link != nil, "data-label-field": g.LabelField != nil}
	for _, name := range []string{"data-fetch", "data-each", "data-link", "data-label-field"} {
		if !have[name] {
			out = append(out, name)
		}
	}
	return out
}
