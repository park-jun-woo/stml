//ff:func feature=stml type=util control=selection
//ff:what exprSources — 조건식 트리의 참조를 왼쪽부터 모은다
package stml

// exprSources collects the references of a guard tree, left to right.
func exprSources(e *GuardExpr) []Source {
	if e == nil {
		return nil
	}
	switch e.Kind {
	case GuardBinary:
		return append(exprSources(e.Left), exprSources(e.Right)...)
	case GuardNot, GuardGroup:
		return exprSources(e.Operand)
	default:
		return []Source{e.Ref}
	}
}
