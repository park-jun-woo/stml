//ff:func feature=stml type=rule control=selection
//ff:what facts.carryProblem — carry 쓰임 하나가 안 되는 까닭(쓰는 요소, 레이아웃 읽기, 넘기는 action 없음), 되면 ""
package stml

import (
	"fmt"

	policy "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/policy"
)

// carryProblem says why the carry use u is not allowed; "" when it is.
func (f *facts) carryProblem(u keyUse) string {
	carried := false
	if len(u.Ref.Path) == 2 && !u.Write && u.Scope.Page != nil && u.Ref.Path[0] == KeyCarry {
		carried = f.carried(u.Scope.Page.Name, u.Ref.Path[1])
	}
	if !judge(policy.CheckingSTV018, map[string]any{
		"key":      u.Ref.Path[0],
		"depth":    len(u.Ref.Path),
		"write":    u.Write,
		"kind":     kindName(u.El.Kind),
		"redirect": u.El.Redirect != nil,
		"layout":   u.Scope.Layout != nil,
		"carried":  carried,
	}) {
		return ""
	}
	path := refText(u.Ref)
	switch {
	case u.Write:
		return fmt.Sprintf("%s is written by an action with data-redirect only", path)
	case u.Scope.Layout != nil:
		return fmt.Sprintf("%s in a layout: a layout is not redirected to", path)
	default:
		return fmt.Sprintf("%s is read, but no action redirecting to %s writes it", path, u.Scope.Page.Name)
	}
}
