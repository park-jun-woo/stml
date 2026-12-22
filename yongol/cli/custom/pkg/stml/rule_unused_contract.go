//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what ruleUnusedContract — 어느 요소도 쓰지 않는 계약을 알린다(STL-014)
package stml

import (
	"maps"
	"slices"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// ruleUnusedContract reports contracts no data-component uses.
func ruleUnusedContract(f *facts) []finding {
	var out []finding
	for _, name := range slices.Sorted(maps.Keys(f.Site.Components)) {
		if judge(policy.CheckingSTL014, map[string]any{"name": name, "items": f.Used}) {
			out = append(out, finding{diagnostic.Pos{File: f.Site.Components[name].File}, "component " + name + " is used by no data-component", "Use it on a page or layout, or remove the contract and its .tsx"})
		}
	}
	return out
}
