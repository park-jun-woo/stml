//ff:func feature=stml type=test control=iteration dimension=1
//ff:what refAttr — 이름 하나 속성 읽기 함수가 읽힌 Ref만 setter로 저장하고, 틀린 값은 STP-007만 낸다
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestRefAttr(t *testing.T) {
	cases := []struct {
		value, bind string
		want        []string
	}{
		{"owner.name", "owner.name", nil},
		{"1x", "", []string{"STP-007@1:18"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<span data-bind="`+c.value+`">x</span>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		b := p.Elements[0].Bind
		ok := (c.bind == "" && b == nil) || (b != nil && b.Name == c.bind && b.Pos.Col == 18)
		if !slices.Equal(got, c.want) || !ok {
			t.Errorf("%q: diags %v, want %v; bind %+v", c.value, got, c.want, b)
		}
	}
}
