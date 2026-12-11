//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readMatch — data-match 원천을 me·필드·item·route·carry 중 하나로 읽고, 다른 원천·틀린 모양은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadMatch(t *testing.T) {
	cases := []struct {
		value string
		kind  SourceKind
		want  []string
	}{
		{"route.Id", SourceRoute, nil},
		{"name", SourceField, nil},
		{"env.flag", "", []string{"STP-007@1:21"}},
		{"a b", "", []string{"STP-007@1:21"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<dialog data-match="`+c.value+`">x</dialog>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		m := p.Elements[0].Match
		ok := (c.kind == "" && m == nil) || (m != nil && m.Kind == c.kind && m.Pos.Col == 21)
		if !slices.Equal(got, c.want) || !ok {
			t.Errorf("%q: diags %v, want %v; match %+v", c.value, got, c.want, m)
		}
	}
}
