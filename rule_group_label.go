//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleGroupLabel — 라벨 없는 사이트맵 그룹 항목을 알린다(STL-008)
package stml

// ruleGroupLabel reports sitemap groups without label text.
func ruleGroupLabel(f *facts) []finding {
	var out []finding
	for _, it := range sitemapItems(f.Site) {
		if len(it.Children) > 0 && it.Page == "" && it.Label == "" {
			out = append(out, finding{it.Pos, "sitemap group has no label: the menu shows an empty heading", "Write the group's label text before its <ul>"})
		}
	}
	return out
}
