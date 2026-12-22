//ff:func feature=stml type=rule control=sequence
//ff:what facts.pageLayoutRef — 페이지 뿌리의 data-layout이 레이아웃을 가리키는지
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// pageLayoutRef reports a data-layout on the page root that names no
// layout.
func (f *facts) pageLayoutRef(p *Page) []finding {
	if p.Root == nil {
		return nil
	}
	a, ok := attrOf(p.Root.Attrs, "data-layout")
	if !ok || !judge(policy.CheckingSTV034, map[string]any{
		"name":    a.Value,
		"page":    true,
		"layouts": f.Layouts,
	}) {
		return nil
	}
	return []finding{{a.ValuePos, layoutRefMessage(a.Value), "Name a file of layouts/"}}
}
