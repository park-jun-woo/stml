//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardAttr — 조건 속성 읽기 함수가 decorator.guard 결과를 setter로 저장한다(오류여도 Guard는 남는다)
package stml

import (
	"testing"
)

func TestGuardAttr(t *testing.T) {
	cases := []struct {
		value string
		diags int
		expr  bool
	}{
		{"ok", 0, true},
		{"(", 1, false},
	}
	for _, c := range cases {
		var got *Guard
		read := guardAttr(func(e *Element, g *Guard) { got = g })
		d := &decorator{kind: kindPage}
		read(d, &Element{Tag: "button"}, Attr{Name: "data-enabled-when", Value: c.value})
		if got == nil || got.Raw != c.value || (got.Expr != nil) != c.expr || len(d.diags) != c.diags {
			t.Errorf("%q: guard %+v, diags %v", c.value, got, d.diags)
		}
	}
}
