//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what extraIndex — data-index 항목 중 둘째부터 진단한다
package stml

import policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"

// extraIndex reports every index item after the first.
func extraIndex(items []*SitemapItem) []finding {
	var out []finding
	for i, it := range items {
		if !judge(policy.CheckingSTV040, map[string]any{"prior": i, "segments": 0}) {
			continue
		}
		out = append(out, finding{it.Pos, "second data-index: the data-entry blocks have one first screen and the other blocks one", "Keep data-index on one item"})
	}
	return out
}
