//ff:func feature=stml type=test control=iteration dimension=1
//ff:what exprSources — 조건식 트리(논리, 부정, 괄호, 비교, 생애주기, 참 여부)의 참조를 왼쪽부터 모으고 nil은 비어 있는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestExprSources(t *testing.T) {
	leaf := func(kind GuardKind, name string) *GuardExpr {
		return &GuardExpr{Kind: kind, Ref: Source{Kind: SourceField, Name: name}}
	}
	tree := &GuardExpr{Kind: GuardBinary, Op: "&&",
		Left:  &GuardExpr{Kind: GuardNot, Operand: &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardBinary, Op: "||", Left: leaf(GuardTruthy, "a"), Right: leaf(GuardCompare, "b")}}},
		Right: leaf(GuardLifecycle, "c")}
	cases := []struct {
		name string
		e    *GuardExpr
		want string
	}{
		{"nil", nil, ""},
		{"single", leaf(GuardTruthy, "x"), "x"},
		{"tree", tree, "a b c"},
	}
	for _, c := range cases {
		var names []string
		for _, s := range exprSources(c.e) {
			names = append(names, s.Name)
		}
		if got := strings.Join(names, " "); got != c.want {
			t.Errorf("%s: exprSources = %q, want %q", c.name, got, c.want)
		}
	}
}
