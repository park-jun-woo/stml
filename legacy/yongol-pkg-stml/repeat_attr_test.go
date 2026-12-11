//ff:func feature=stml type=test control=iteration dimension=1
//ff:what repeatAttr — data-min·data-max를 0 이상 개수로 읽어 Repeat의 Min·Max에 채우고, 개수가 아니면 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestRepeatAttr(t *testing.T) {
	cases := []struct {
		attrs    string
		want     []string
		min, max int
		none     bool
	}{
		{`data-min="1" data-max="3"`, nil, 1, 3, false},
		{`data-max="2"`, nil, 0, 2, false},
		{`data-min="0"`, nil, 0, 0, false},
		{`data-min="x"`, []string{"STP-007@1:21"}, 0, 0, true},
		{`data-max="-1"`, []string{"STP-007@1:21"}, 0, 0, true},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<fieldset `+c.attrs+`>x</fieldset>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		r := p.Elements[0].Repeat
		ok := (c.none && r == nil) || (r != nil && r.Min == c.min && r.Max == c.max)
		if !slices.Equal(got, c.want) || !ok {
			t.Errorf("%s: diags %v, want %v; repeat %+v", c.attrs, got, c.want, r)
		}
	}
}
