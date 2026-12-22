//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what eventKeyAt — 이벤트 키 하나: 둘째 쓰는 컴포넌트부터, 그리고 읽는 쪽 문제를 진단한다
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// eventKeyAt reports an event key written by more than one component and
// its reader problems.
func eventKeyAt(s *scope, k *keyInfo) []finding {
	var out []finding
	if judge(policy.CheckingSTV048, map[string]any{"event": k.event(), "writers": len(k.Writers)}) {
		for _, w := range k.Writers[1:] {
			out = append(out, finding{w.Ref.Pos, fmt.Sprintf("event key ctx[%q] is written by %d components: an event has one source", k.Name, len(k.Writers)), "Give each component event its own key"})
		}
	}
	return append(out, eventReaderProblem(k)...)
}
