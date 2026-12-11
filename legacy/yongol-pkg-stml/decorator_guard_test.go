//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.guard — 조건 속성 값을 식으로 파싱하고, 구문 오류는 값 안 그 자리(줄바꿈 따라감)에 STP-007을 내되 Expr 없는 Guard를 남긴다
package stml

import (
	"fmt"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuard(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		expr  bool
	}{
		{"status = 'active' && !done", nil, true},
		{"status =", []string{"STP-007@1:27"}, false},
		{"a == b", []string{"STP-007@1:21"}, false},
		{"a &&\n  (b", []string{"STP-007@2:5"}, false},
	}
	for _, c := range cases {
		d := &decorator{kind: kindPage}
		a := Attr{Name: "data-state", Value: c.value, Pos: diagnostic.Pos{File: "p.html", Line: 1, Col: 7}, ValuePos: diagnostic.Pos{File: "p.html", Line: 1, Col: 19}}
		g := d.guard(a)
		var got []string
		for _, x := range d.diags {
			got = append(got, fmt.Sprintf("%s@%d:%d", x.Code, x.Line, x.Col))
		}
		if !slices.Equal(got, c.want) || g.Raw != c.value || g.Pos != a.ValuePos || (g.Expr != nil) != c.expr {
			t.Errorf("%q: diags %v, want %v; guard %+v", c.value, got, c.want, g)
		}
	}
}
