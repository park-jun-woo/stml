//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readParam — data-param-<이름>을 camelCase 이름·원문 접미·원천으로 읽고, 이름 없음은 속성 위치에, 허용되지 않은 원천은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadParam(t *testing.T) {
	cases := []struct {
		attr string
		want []string
		ok   func(ps []Param) bool
	}{
		{`data-param-gallery-id="route.Id"`, nil, func(ps []Param) bool {
			return len(ps) == 1 && ps[0].Name == "galleryId" && ps[0].Attr == "gallery-id" && ps[0].Source.Kind == SourceRoute && ps[0].Source.Name == "Id" && ps[0].Source.Pos.Col == 30 && ps[0].Pos.Col == 7
		}},
		{`data-param-page="1"`, nil, func(ps []Param) bool {
			return len(ps) == 1 && ps[0].Source.Kind == SourceLiteral && ps[0].Source.Name == "1"
		}},
		{`data-param-1x="route.Id"`, []string{"STP-007@1:7"}, func(ps []Param) bool { return ps == nil }},
		{`data-param-x="env.flag"`, []string{"STP-007@1:21"}, func(ps []Param) bool { return ps == nil }},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main `+c.attr+`>x</main>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(p.Elements[0].Params) {
			t.Errorf("%s: diags %v, want %v; params %+v", c.attr, got, c.want, p.Elements[0].Params)
		}
	}
}
