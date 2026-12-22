//ff:func feature=stml type=rule control=sequence
//ff:what routeParamAt — route 읽기 하나가 페이지 경로 마디를 가리키는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// routeParamAt reports a page's route read naming no segment of its route.
func routeParamAt(u keyUse) []finding {
	if u.Scope.Page == nil || len(u.Ref.Path) != 2 {
		return nil
	}
	p := u.Scope.Page
	if !judge(policy.CheckingSTV028, map[string]any{
		"key":      u.Ref.Path[0],
		"write":    u.Write,
		"field":    u.Ref.Path[1],
		"segments": routeParams(p.Route),
	}) {
		return nil
	}
	return []finding{{u.Ref.Pos, fmt.Sprintf("%s: route %s of page %s has no segment :%s", refText(u.Ref), p.Route, p.Name, u.Ref.Path[1]), "Add the segment to data-route on the page root, or read another one"}}
}
