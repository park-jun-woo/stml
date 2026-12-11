//ff:func feature=stml type=test control=sequence
//ff:what pageFetchOps — 페이지 어디에 있든 data-fetch의 operationId를 모으고 fetch 없는 요소는 빼는지 본다
package stml

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestPageFetchOps(t *testing.T) {
	inner := &Element{Fetch: &Ref{Name: "GetB"}}
	p := &Page{Elements: []*Element{{Tag: "main", Fetch: &Ref{Name: "ListA"}, Children: []Child{
		{Element: &Element{Tag: "div", Children: []Child{{Element: inner}}}},
		{Element: &Element{Fetch: &Ref{Name: "ListA"}}},
		{Element: &Element{Action: &Ref{Name: "Create"}}},
	}}}}
	if got := strings.Join(slices.Sorted(maps.Keys(pageFetchOps(p))), " "); got != "GetB ListA" {
		t.Errorf("pageFetchOps = %q, want %q", got, "GetB ListA")
	}
	if got := pageFetchOps(&Page{}); got == nil || len(got) != 0 {
		t.Errorf("empty page: pageFetchOps = %v, want empty non-nil set", got)
	}
}
