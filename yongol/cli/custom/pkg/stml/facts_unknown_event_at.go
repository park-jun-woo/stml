//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what facts.unknownEventAt — 컴포넌트 요소 하나의 data-out 이름마다 이벤트가 있는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// unknownEventAt reports the data-out names of a component that its
// contract does not list in events.
func (f *facts) unknownEventAt(s *scope, el *Element) []finding {
	c := contractOf(f.Site, el)
	if c == nil || el.Out == nil {
		return nil
	}
	var out []finding
	for _, e := range el.Out.Entries {
		if judge(policy.CheckingSTV055, map[string]any{"name": e.Name, "items": c.Events}) {
			out = append(out, finding{e.NamePos, fmt.Sprintf("component %s has no event %s", c.Name, e.Name), fmt.Sprintf("Add %s to events in components/%s.yaml, or drop it", e.Name, c.Name)})
		}
	}
	return out
}
