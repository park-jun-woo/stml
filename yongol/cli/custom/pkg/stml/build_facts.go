//ff:func feature=stml type=util control=iteration dimension=1
//ff:what buildFacts — 사이트에서 검사 사실(페이지·레이아웃 범위, ctx 쓰임, 이름표)을 만든다
package stml

// buildFacts builds the facts of site: one scope per page and layout.
func buildFacts(site *Site) *facts {
	f := &facts{Site: site, Pages: map[string]*Page{}, Layouts: map[string]*Layout{}, Fetched: map[string]bool{}, Used: map[string]bool{}}
	for _, p := range site.Pages {
		f.Pages[p.Name] = p
		f.addScope(&scope{Page: p, Elements: p.Elements})
	}
	for _, l := range site.Layouts {
		f.Layouts[l.Name] = l
		f.addScope(&scope{Layout: l, Elements: l.Elements})
	}
	return f
}
