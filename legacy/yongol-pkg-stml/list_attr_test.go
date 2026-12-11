//ff:func feature=stml type=test control=iteration dimension=1
//ff:what listAttr — 이름 목록 속성 읽기 함수가 decorator.refs 결과(항목 위치 포함)를 setter로 저장한다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestListAttr(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		names []string
	}{
		{"ListA  ListB", nil, []string{"ListA", "ListB"}},
		{"ListA bad", []string{"STP-007@1:31"}, []string{"ListA"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main data-invalidates="`+c.value+`">x</main>`))
		var got, names []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, r := range p.Elements[0].Invalidates {
			names = append(names, fmt.Sprintf("%s@%d", r.Name, r.Pos.Col))
		}
		if !slices.Equal(got, c.want) || len(names) != len(c.names) || names[0] != "ListA@25" {
			t.Errorf("%q: diags %v, want %v; refs %v", c.value, got, c.want, names)
		}
	}
}
