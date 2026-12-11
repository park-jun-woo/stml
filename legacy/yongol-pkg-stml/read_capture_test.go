//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readCapture — data-capture의 "<응답 필드> -> <싱크>" 항목을 Capture로 읽고 싱크가 아닌 항목은 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadCapture(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		caps  []string
	}{
		{"token -> auth.token, user.role -> auth.claims.role", nil, []string{"token@21>auth.token@30", "user.role@42>auth.claims.role@55"}},
		{"token -> auth.token, x -> bad", []string{"STP-007@1:42"}, []string{"token@21>auth.token@30"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<form data-capture="`+c.value+`">x</form>`))
		var got, caps []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, cp := range p.Elements[0].Captures {
			caps = append(caps, fmt.Sprintf("%s@%d>%s@%d", cp.Field.Name, cp.Field.Pos.Col, cp.Sink.Name, cp.Sink.Pos.Col))
		}
		if !slices.Equal(got, c.want) || !slices.Equal(caps, c.caps) {
			t.Errorf("%q: diags %v, want %v; captures %v, want %v", c.value, got, c.want, caps, c.caps)
		}
	}
}
