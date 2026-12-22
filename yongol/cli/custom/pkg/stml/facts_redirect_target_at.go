//ff:func feature=stml type=rule control=sequence
//ff:what facts.redirectTargetAt — 요소 하나의 data-redirect가 페이지를 가리키는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// redirectTargetAt reports a data-redirect of el that names no page.
func (f *facts) redirectTargetAt(s *scope, el *Element) []finding {
	if el.Redirect == nil || !judge(policy.CheckingSTV031, map[string]any{"name": el.Redirect.Name, "items": f.Pages}) {
		return nil
	}
	return []finding{{el.Redirect.Pos, fmt.Sprintf("data-redirect names %s, which is no page (%s.html)", el.Redirect.Name, el.Redirect.Name), "Name a page file of this frontend directory"}}
}
