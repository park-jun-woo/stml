//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what facts.linkTargetAt — 요소 하나의 data-link 이름마다 페이지가 있는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// linkTargetAt reports the data-link names of el that are no page.
func (f *facts) linkTargetAt(s *scope, el *Element) []finding {
	var out []finding
	for _, l := range el.Links {
		if judge(policy.CheckingSTV029, map[string]any{"name": l.Name, "items": f.Pages}) {
			out = append(out, finding{l.Pos, fmt.Sprintf("data-link names %s, which is no page (%s.html)", l.Name, l.Name), "Name a page file of this frontend directory"})
		}
	}
	return out
}
