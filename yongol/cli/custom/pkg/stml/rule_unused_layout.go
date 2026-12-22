//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what ruleUnusedLayout — 어느 페이지도 쓰지 않는 레이아웃을 알린다(STL-010)
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// ruleUnusedLayout reports layouts no page uses (by its root or its
// sitemap block).
func ruleUnusedLayout(f *facts) []finding {
	used := map[string]bool{}
	for _, p := range f.Site.Pages {
		used[p.Layout] = true
	}
	var out []finding
	for _, s := range f.Scopes {
		if s.Layout != nil && judge(policy.CheckingSTL010, map[string]any{"name": s.Layout.Name, "items": used}) {
			out = append(out, finding{s.pos(), "layout " + s.Layout.Name + " is used by no page", "Name it in data-layout on a page root or a sitemap block, or remove it"})
		}
	}
	return out
}
