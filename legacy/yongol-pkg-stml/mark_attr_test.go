//ff:func feature=stml type=test control=iteration dimension=1
//ff:what markAttr — 값 없는 속성 읽기 함수가 값이 없을 때만 setter를 부르고, 값이 있으면 STP-007만 낸다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestMarkAttr(t *testing.T) {
	cases := []struct {
		attr   string
		outlet bool
		want   []string
	}{
		{`data-outlet`, true, nil},
		{`data-outlet="main"`, false, []string{"STP-007@1:20"}},
	}
	for _, c := range cases {
		l, ds := ParseLayout("app.html", []byte(`<slot `+c.attr+`></slot>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || l.Elements[0].Outlet != c.outlet {
			t.Errorf("%s: diags %v, want %v; outlet %v", c.attr, got, c.want, l.Elements[0].Outlet)
		}
	}
}
