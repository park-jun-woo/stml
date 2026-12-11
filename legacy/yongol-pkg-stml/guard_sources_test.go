//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardSources — nil 조건과 구문 오류(Expr nil) 조건은 원천이 없고 나머지는 식의 참조를 돌려주는지 본다
package stml

import (
	"strings"
	"testing"
)

func TestGuardSources(t *testing.T) {
	cases := []struct {
		name string
		g    *Guard
		want []string
	}{
		{"nil guard", nil, nil},
		{"unparsed guard", &Guard{Raw: "a &&"}, nil},
		{"parsed guard", &Guard{Expr: &GuardExpr{Kind: GuardBinary, Left: &GuardExpr{Kind: GuardTruthy, Ref: Source{Name: "a"}}, Right: &GuardExpr{Kind: GuardCompare, Ref: Source{Name: "b"}}}}, []string{"a", "b"}},
	}
	for _, c := range cases {
		var got []string
		for _, s := range guardSources(c.g) {
			got = append(got, s.Name)
		}
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%s: guardSources = %v, want %v", c.name, got, c.want)
		}
	}
}
