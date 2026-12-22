//ff:func feature=stml type=rule control=iteration dimension=1
//ff:what sharedKeyAt — 응답 키 하나의 둘째 쓰는 곳부터 진단한다
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// sharedKeyAt reports every writer of a response key after the first.
func sharedKeyAt(s *scope, k *keyInfo) []finding {
	if !judge(policy.CheckingSTV047, map[string]any{"writers": len(k.Writers), "kinds": k.writerKinds()}) {
		return nil
	}
	var out []finding
	for _, w := range k.Writers[1:] {
		out = append(out, finding{w.Ref.Pos, fmt.Sprintf("ctx[%q] is written by %d elements: a response key has one writer", k.Name, len(k.Writers)), "Write the action result to its own key; to refresh a fetch after an action, list the fetch op in data-invalidates"})
	}
	return out
}
