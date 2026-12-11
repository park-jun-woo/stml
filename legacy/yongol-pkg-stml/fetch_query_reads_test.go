//ff:func feature=stml type=test control=iteration dimension=1
//ff:what fetchQueryReads — 그 op의 data-fetch들이 query.*로 읽는 이름만 모으고 다른 fetch·다른 원천은 빼는지 본다
package stml

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestFetchQueryReads(t *testing.T) {
	prm := func(kind SourceKind, name string) Param { return Param{Source: Source{Kind: kind, Name: name}} }
	a1 := &Element{Fetch: &Ref{Name: "ListA"}, Params: []Param{prm(SourceQuery, "page"), prm(SourceRoute, "ID")}}
	b := &Element{Fetch: &Ref{Name: "ListB"}, Params: []Param{prm(SourceQuery, "other")}}
	a2 := &Element{Fetch: &Ref{Name: "ListA"}, Params: []Param{prm(SourceQuery, "sort")}}
	plain := &Element{Params: []Param{prm(SourceQuery, "loose")}, Children: []Child{{Element: a2}}}
	p := &Page{Elements: []*Element{{Tag: "main", Children: []Child{{Element: a1}, {Element: b}, {Element: plain}}}}}
	cases := []struct {
		op, want string
	}{
		{"ListA", "page sort"},
		{"ListB", "other"},
		{"Missing", ""},
	}
	for _, c := range cases {
		if got := strings.Join(slices.Sorted(maps.Keys(fetchQueryReads(p, c.op))), " "); got != c.want {
			t.Errorf("fetchQueryReads(%q) = %q, want %q", c.op, got, c.want)
		}
	}
}
