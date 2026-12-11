//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.classes — class 토큰마다 위치와 함께 Element.Classes에 남기고, 유틸리티·임의 값·변형 접두 토큰은 그 토큰 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestClasses(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		names []string
		cols  []int
	}{
		{"", nil, nil, nil},
		{"card  btn-primary", nil, []string{"card", "btn-primary"}, []int{14, 20}},
		{"card hover:x p-[3px] card", []string{"STP-007@1:19", "STP-007@1:27"}, []string{"card", "card"}, []int{14, 35}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main class="`+c.value+`">x</main>`))
		var got, names []string
		var cols []int
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, r := range p.Elements[0].Classes {
			names, cols = append(names, r.Name), append(cols, r.Pos.Col)
		}
		if !slices.Equal(got, c.want) || !slices.Equal(names, c.names) || !slices.Equal(cols, c.cols) {
			t.Errorf("%q: diags %v, want %v; classes %v %v, want %v %v", c.value, got, c.want, names, cols, c.names, c.cols)
		}
	}
}
