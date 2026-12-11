//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what stml32IslandUses — 같은 아일랜드 컴포넌트가 곳마다 다른 data-uses를 선언하는가(권고)
package stml

import "fmt"

// stml32IslandUses reports an island component declared with a different
// data-uses set than its first use: the operations a component calls are a
// property of the component, so the contracts have drifted.
func stml32IslandUses(site *Site) []finding {
	var out []finding
	first := map[string]string{}
	for _, v := range walkSite(site) {
		c := v.El.Component
		if c == nil {
			continue
		}
		uses := refNames(v.El.Uses)
		if prev, ok := first[c.Name]; ok && prev != uses {
			out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("island %q declares data-uses %q here but %q where it is first used", c.Name, uses, prev), Advice: "Declare the same operations at every use"})
			continue
		}
		first[c.Name] = uses
	}
	return out
}
