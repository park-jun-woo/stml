//ff:func feature=stml type=rule control=selection
//ff:what facts.carryProblem — carry 쓰임 하나가 안 되는 까닭(쓰는 요소, 레이아웃 읽기, 넘기는 action 없음), 되면 ""
package stml

import "fmt"

// carryProblem says why the carry use u is not allowed; "" when it is.
func (f *facts) carryProblem(u keyUse) string {
	path := refText(u.Ref)
	switch {
	case u.Write && (u.El.Kind != KindAction || u.El.Redirect == nil):
		return fmt.Sprintf("%s is written by an action with data-redirect only", path)
	case u.Write:
		return ""
	case u.Scope.Layout != nil:
		return fmt.Sprintf("%s in a layout: a layout is not redirected to", path)
	case !f.carried(u.Scope.Page.Name, u.Ref.Path[1]):
		return fmt.Sprintf("%s is read, but no action redirecting to %s writes it", path, u.Scope.Page.Name)
	}
	return ""
}
