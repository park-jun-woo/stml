//ff:func feature=stml type=rule control=selection
//ff:what reservedReadAt — 읽기 하나가 예약 키 읽기 규칙을 어기는지
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// reservedReadAt reports u when it reads a reserved key the wrong way.
func reservedReadAt(u keyUse) []finding {
	name := u.Ref.Path[0]
	if !judge(policy.CheckingSTV046, map[string]any{
		"write":  u.Write,
		"key":    name,
		"depth":  len(u.Ref.Path),
		"layout": u.Scope.Layout != nil,
	}) {
		return nil
	}
	switch {
	case len(u.Ref.Path) == 1:
		return []finding{{u.Ref.Pos, fmt.Sprintf("%s reads the whole reserved key: read one field", refText(u.Ref)), fmt.Sprintf(`Write ctx[%q]["name"]`, name)}}
	case name == KeySession:
		return []finding{{u.Ref.Pos, `ctx["session"] is write-only: the generated client keeps the tokens`, "Read the signed-in user from ctx[\"current-claim\"]"}}
	default:
		return []finding{{u.Ref.Pos, `a layout has no route segments to read`, "Read ctx[\"route\"] in the page"}}
	}
}
