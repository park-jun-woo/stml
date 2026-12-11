//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleLayoutRef — 페이지 뿌리·사이트맵 블록의 data-layout이 없는 레이아웃을 가리키면 진단한다(STV-034)
package stml

// ruleLayoutRef reports data-layout values naming no layouts/<name>.html.
func ruleLayoutRef(f *facts) []finding {
	var out []finding
	for _, p := range f.Site.Pages {
		out = append(out, f.pageLayoutRef(p)...)
	}
	for _, b := range sitemapBlocks(f.Site) {
		if b.Layout != "" && f.Layouts[b.Layout] == nil {
			out = append(out, finding{b.Pos, layoutRefMessage(b.Layout), "Name a file of layouts/"})
		}
	}
	return out
}
