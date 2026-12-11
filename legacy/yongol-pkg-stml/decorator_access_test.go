//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.access — data-access 값을 guest·public·auth·pending:<용도>로 읽고 그 밖은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestAccess(t *testing.T) {
	cases := []struct {
		value, kind, purpose string
		want                 []string
	}{
		{"guest", "guest", "", nil},
		{"public", "public", "", nil},
		{"auth", "auth", "", nil},
		{"pending:mfa", "pending", "mfa", nil},
		{"auth:x", "", "", []string{"STP-007@1:20"}},
		{"pending:9", "", "", []string{"STP-007@1:20"}},
		{"admin", "", "", []string{"STP-007@1:20"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main data-access="`+c.value+`">x</main>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		a := p.Elements[0].Access
		ok := (c.kind == "" && a == nil) || (a != nil && a.Kind == c.kind && a.Purpose == c.purpose && a.Pos.Col == 20)
		if !slices.Equal(got, c.want) || !ok {
			t.Errorf("%q: diags %v, want %v; access %+v", c.value, got, c.want, a)
		}
	}
}
