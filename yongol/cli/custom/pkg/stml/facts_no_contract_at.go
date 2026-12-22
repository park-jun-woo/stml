//ff:func feature=contract type=rule control=sequence
//ff:what facts.noContractAt — 컴포넌트 요소 하나의 계약이 있는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// noContractAt reports a component element without a contract.
func (f *facts) noContractAt(s *scope, el *Element) []finding {
	if !judge(policy.CheckingSTV052, map[string]any{"kind": kindName(el.Kind), "contracts": f.Site.Components, "name": el.Name}) {
		return nil
	}
	return []finding{{el.NamePos, fmt.Sprintf("component %s has no contract components/%s.yaml", el.Name, el.Name), "Write the contract: props, required and events"}}
}
