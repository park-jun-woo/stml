//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what facts.invalidatesAt — 요소 하나의 data-invalidates op마다 fetch하는 곳이 있는지
package stml

import "fmt"

// invalidatesAt reports the data-invalidates ops of el that nothing
// fetches.
func (f *facts) invalidatesAt(s *scope, el *Element) []finding {
	var out []finding
	for _, op := range el.Invalidates {
		if !f.Fetched[op.Name] {
			out = append(out, finding{op.Pos, fmt.Sprintf("data-invalidates names %s, which no data-fetch of the site reads", op.Name), "Name the op of a data-fetch whose result the action changes"})
		}
	}
	return out
}
