//ff:func feature=stml type=util control=sequence
//ff:what guardSources — 조건식이 참조하는 원천 전부(nil 조건·구문 오류는 없음)
package stml

// guardSources returns every reference of g's expression in order.
func guardSources(g *Guard) []Source {
	if g == nil {
		return nil
	}
	return exprSources(g.Expr)
}
