//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.refs — 구분자로 나눈 이름 목록을 위치와 함께 읽고, 빈 목록은 속성 위치에, 모양이 틀린 항목은 항목 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestRefs(t *testing.T) {
	cases := []struct {
		attr  string
		want  []string
		names []string
		cols  []int
	}{
		{`data-feature="billing  report"`, nil, []string{"billing", "report"}, []int{21, 30}},
		{`data-feature=""`, []string{"STP-007@1:7"}, nil, nil},
		{`data-roles="admin, ,x!"`, []string{"STP-007@1:26", "STP-007@1:27"}, []string{"admin"}, []int{19}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main `+c.attr+`>x</main>`))
		var got, names []string
		var cols []int
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, r := range append(p.Elements[0].Features, p.Elements[0].Roles...) {
			names, cols = append(names, r.Name), append(cols, r.Pos.Col)
		}
		if !slices.Equal(got, c.want) || !slices.Equal(names, c.names) || !slices.Equal(cols, c.cols) {
			t.Errorf("%s: diags %v, want %v; refs %v %v", c.attr, got, c.want, names, cols)
		}
	}
}
