//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.marker — 값 없는 속성(빈 값 포함)은 참, 값이 있으면 값 위치에 STP-007을 내고 거짓
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestMarker(t *testing.T) {
	cases := []struct {
		attr   string
		reauth bool
		want   []string
	}{
		{`data-reauth`, true, nil},
		{`data-reauth=""`, true, nil},
		{`data-reauth="yes"`, false, []string{"STP-007@1:20"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main `+c.attr+`>x</main>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || p.Elements[0].Reauth != c.reauth {
			t.Errorf("%s: diags %v, want %v; reauth %v", c.attr, got, c.want, p.Elements[0].Reauth)
		}
	}
}
