//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what kindConflictAt — 요소 하나의 둘째 종류 표시부터 진단한다
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// kindConflictAt reports every kind marker of el after the first.
func kindConflictAt(s *scope, el *Element) []finding {
	markers := markerAttrs(el)
	if !judge(policy.CheckingSTV056, map[string]any{"markers": len(markers)}) {
		return nil
	}
	var out []finding
	for _, a := range markers[1:] {
		out = append(out, finding{a.Pos, fmt.Sprintf("%s on an element that already has %s: an element does one thing", a.Name, markers[0].Name), "Nest a child element for the second call or component"})
	}
	return out
}
