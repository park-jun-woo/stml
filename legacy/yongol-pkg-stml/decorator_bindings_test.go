//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.bindings — 쉼표로 나눈 매핑 항목을 읽고, 나쁜 항목은 그 항목 위치에 STP-007로 알리고 뺀다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestBindings(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		to    []string
	}{
		{"title <- 'x', n <- item.name", nil, []string{"title", "n"}},
		{"title <- 'x', bad, n <- item.name", []string{"STP-007@1:33"}, []string{"title", "n"}},
		{"", []string{"STP-007@1:19"}, nil},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main data-props="`+c.value+`">x</main>`))
		var got, to []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		for _, b := range p.Elements[0].Props {
			to = append(to, b.To.Name)
		}
		if !slices.Equal(got, c.want) || !slices.Equal(to, c.to) {
			t.Errorf("%q: diags %v, want %v; props %v", c.value, got, c.want, to)
		}
	}
}
