//ff:func feature=stml type=rule control=sequence
//ff:what unwrittenAt — 읽기 하나가 쓰는 곳 없는 키를 읽는지
package stml

import "fmt"

// unwrittenAt reports u when it reads a non-reserved key nothing writes.
func unwrittenAt(u keyUse) []finding {
	name := u.Ref.Path[0]
	if u.Write || reservedKeys[name] || len(u.Scope.Keys[name].Writers) > 0 {
		return nil
	}
	return []finding{{u.Ref.Pos, fmt.Sprintf("%s is read, but nothing in this file writes ctx[%q]", refText(u.Ref), name), "Write the key with the data-out of a fetch, action or component, or read a reserved key (route, query, current-claim, carry, env)"}}
}
