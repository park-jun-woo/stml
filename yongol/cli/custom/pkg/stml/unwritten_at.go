//ff:func feature=stml type=rule control=sequence
//ff:what unwrittenAt — 읽기 하나가 쓰는 곳 없는 키를 읽는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// unwrittenAt reports u when it reads a non-reserved key nothing writes.
func unwrittenAt(u keyUse) []finding {
	name := u.Ref.Path[0]
	writers := 0
	if k := u.Scope.Keys[name]; k != nil {
		writers = len(k.Writers)
	}
	if !judge(policy.CheckingSTV044, map[string]any{
		"key":     name,
		"write":   u.Write,
		"writers": writers,
	}) {
		return nil
	}
	return []finding{{u.Ref.Pos, fmt.Sprintf("%s is read, but nothing in this file writes ctx[%q]", refText(u.Ref), name), "Write the key with the data-out of a fetch, action or component, or read a reserved key (route, query, current-claim, carry, env)"}}
}
