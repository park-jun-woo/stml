//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readLogout — data-logout: 값 없으면 클라이언트만 끝내는 빈 Ref(속성 위치), 값은 서버 operationId, 틀린 값은 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadLogout(t *testing.T) {
	cases := []struct {
		attr string
		want []string
		ok   func(r *Ref) bool
	}{
		{`data-logout`, nil, func(r *Ref) bool { return r != nil && r.Name == "" && r.Pos.Col == 9 }},
		{`data-logout="Logout"`, nil, func(r *Ref) bool { return r != nil && r.Name == "Logout" && r.Pos.Col == 22 }},
		{`data-logout="bad"`, []string{"STP-007@1:22"}, func(r *Ref) bool { return r == nil }},
	}
	for _, c := range cases {
		l, ds := ParseLayout("app.html", []byte(`<button `+c.attr+`>x</button>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(l.Elements[0].Logout) {
			t.Errorf("%s: diags %v, want %v; logout %+v", c.attr, got, c.want, l.Elements[0].Logout)
		}
	}
}
