//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what facts.missingPropAt — 컴포넌트 요소 하나가 계약의 필수 prop을 모두 넘기는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// missingPropAt reports the required props of a component's contract its
// data-in does not pass.
func (f *facts) missingPropAt(s *scope, el *Element) []finding {
	c := contractOf(f.Site, el)
	if c == nil {
		return nil
	}
	inputs := entryNames(el.In)
	var out []finding
	for _, name := range c.Required {
		if judge(policy.CheckingSTV054, map[string]any{"required": name, "inputs": inputs}) {
			out = append(out, finding{el.NamePos, fmt.Sprintf("component %s needs prop %s (required in components/%s.yaml)", c.Name, name, c.Name), fmt.Sprintf(`Pass it: data-in='{%s: ctx["key"]}'`, name)})
		}
	}
	return out
}
