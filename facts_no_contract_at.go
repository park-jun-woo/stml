//ff:func feature=contract type=rule control=sequence
//ff:what facts.noContractAt — 컴포넌트 요소 하나의 계약이 있는지
package stml

import "fmt"

// noContractAt reports a component element without a contract.
func (f *facts) noContractAt(s *scope, el *Element) []finding {
	if el.Kind != KindComponent || f.Site.Components[el.Name] != nil {
		return nil
	}
	return []finding{{el.NamePos, fmt.Sprintf("component %s has no contract components/%s.yaml", el.Name, el.Name), "Write the contract: props, required and events"}}
}
