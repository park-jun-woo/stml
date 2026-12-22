//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what segmentsUnreadAt — 페이지 하나의 경로 마디 중 읽히지 않는 것
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// segmentsUnreadAt reports the route segments of a page scope that no
// element reads.
func segmentsUnreadAt(s *scope) []finding {
	if s.Page == nil {
		return nil
	}
	var out []finding
	for _, name := range routeParams(s.Page.Route) {
		if judge(policy.CheckingSTL007, map[string]any{"reads": routeReads(s, name)}) {
			out = append(out, finding{s.Page.RoutePos, fmt.Sprintf("route segment :%s is read by no ctx[\"route\"][%q]", name, name), "Read it in a data-in, or drop the segment"})
		}
	}
	return out
}
