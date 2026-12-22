//ff:func feature=contract type=rule control=iteration dimension=1
//ff:what ruleNoTSX — 구현(.tsx) 없는 계약을 진단한다(STV-025)
package stml

import (
	"fmt"
	"maps"
	"slices"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

	"github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"
)

// ruleNoTSX reports contracts without components/<name>.tsx.
func ruleNoTSX(f *facts) []finding {
	var out []finding
	for _, name := range slices.Sorted(maps.Keys(f.Site.Components)) {
		if c := f.Site.Components[name]; judge(policy.CheckingSTV025, map[string]any{"tsx": c.TSX}) {
			out = append(out, finding{diagnostic.Pos{File: c.File}, fmt.Sprintf("component %s has no implementation components/%s.tsx", name, name), fmt.Sprintf("Write components/%s.tsx exporting function %s", name, pascal(name))})
		}
	}
	return out
}
