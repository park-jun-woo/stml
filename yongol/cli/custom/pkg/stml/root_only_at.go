//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what rootOnlyAt — 요소 하나가 페이지 뿌리가 아닌데 페이지 속성을 가졌는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// rootOnlyAt reports the page attributes of el unless el is a page root.
func rootOnlyAt(s *scope, el *Element) []finding {
	var out []finding
	for _, a := range el.Attrs {
		if judge(policy.CheckingSTV001, map[string]any{
			"attr":  a.Name,
			"page":  s.Page != nil,
			"child": el.Parent != nil,
		}) {
			out = append(out, finding{a.Pos, fmt.Sprintf("%s is a page attribute: it goes on the page root, not on an inner element or in a layout", a.Name), "Move it to the page root element (or to the sitemap block)"})
		}
	}
	return out
}
