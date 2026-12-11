//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what facts.unknownPropAt — 컴포넌트 요소 하나의 data-in 이름마다 prop이 있는지
package stml

import "fmt"

// unknownPropAt reports the data-in names of a component that its
// contract does not list in props.
func (f *facts) unknownPropAt(s *scope, el *Element) []finding {
	c := contractOf(f.Site, el)
	if c == nil || el.In == nil {
		return nil
	}
	var out []finding
	for _, e := range el.In.Entries {
		if c.Props[e.Name] == nil {
			out = append(out, finding{e.NamePos, fmt.Sprintf("component %s has no prop %s", c.Name, e.Name), fmt.Sprintf("Add %s to props in components/%s.yaml, or drop it", e.Name, c.Name)})
		}
	}
	return out
}
