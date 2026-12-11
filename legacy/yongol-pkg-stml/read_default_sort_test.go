//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readDefaultSort — data-default-sort "<키> asc|desc"를 키 위치와 방향으로 읽고, 다른 모양은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadDefaultSort(t *testing.T) {
	cases := []struct {
		value string
		want  []string
		ok    func(s *SortOrder) bool
	}{
		{" created_at  desc", nil, func(s *SortOrder) bool { return s.Key.Name == "created_at" && s.Key.Pos.Col == 27 && s.Desc }},
		{"name asc", nil, func(s *SortOrder) bool { return s.Key.Name == "name" && s.Key.Pos.Col == 26 && !s.Desc }},
		{"name", []string{"STP-007@1:26"}, func(s *SortOrder) bool { return s == nil }},
		{"name up", []string{"STP-007@1:26"}, func(s *SortOrder) bool { return s == nil }},
		{"!x asc", []string{"STP-007@1:26"}, func(s *SortOrder) bool { return s == nil }},
		{"a asc b", []string{"STP-007@1:26"}, func(s *SortOrder) bool { return s == nil }},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main data-default-sort="`+c.value+`">x</main>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || !c.ok(p.Elements[0].DefaultSort) {
			t.Errorf("%q: diags %v, want %v; sort %+v", c.value, got, c.want, p.Elements[0].DefaultSort)
		}
	}
}
