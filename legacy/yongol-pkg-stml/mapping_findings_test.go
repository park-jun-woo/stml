//ff:func feature=stml type=test control=iteration dimension=1
//ff:what mappingFindings — 짝마다 이유(route.* 불가·없는 마디)·두 번 채움을 원천 위치에, 빠진 필수 마디를 짝 목록 위치에 보고한다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestMappingFindings(t *testing.T) {
	at := func(col int) diagnostic.Pos { return diagnostic.Pos{File: "a.html", Line: 2, Col: col} }
	target := &Page{Name: "unit-info", Elements: []*Element{{Route: &Ref{Name: "/units/:BuildingID/:UnitID/:PhotoID?"}}}}
	m := paramMapping{
		Attr:   "data-link-params",
		Target: target,
		Pos:    at(1),
		Binds: []Binding{
			{From: Source{Kind: SourceRoute, Name: "X", Pos: at(10)}, To: Ref{Name: "BuildingID"}},
			{From: Source{Kind: SourceItem, Name: "b", Pos: at(20)}, To: Ref{Name: "BuildingID"}},
			{From: Source{Kind: SourceItem, Name: "c", Pos: at(30)}, To: Ref{Name: "BuildingID"}},
			{From: Source{Kind: SourceItem, Name: "z", Pos: at(40)}, To: Ref{Name: "Nope"}},
			{From: Source{Kind: SourceItem, Name: "p", Pos: at(50)}, To: Ref{Name: "PhotoID"}},
		},
	}
	route := " (target \"unit-info\" is mounted at /units/:BuildingID/:UnitID/:PhotoID?)"
	want := []finding{
		{Pos: at(10), Message: "data-link-params: route.X has no route here (layouts and the sitemap render on every page)" + route},
		{Pos: at(30), Message: "data-link-params fills :BuildingID twice"},
		{Pos: at(40), Message: "data-link-params: :Nope is not a segment of the target route" + route},
		{Pos: at(1), Message: "required segment :UnitID of /units/:BuildingID/:UnitID/:PhotoID? (page \"unit-info\") is not filled", Advice: "Add data-link-params=\"<source> -> UnitID\""},
	}
	got := mappingFindings(m)
	if len(got) != len(want) {
		t.Fatalf("got %d findings: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("#%d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
	m.RouteSource = true
	m.Binds = []Binding{{From: Source{Kind: SourceRoute, Name: "B"}, To: Ref{Name: "BuildingID"}}, {From: Source{Kind: SourceItem, Name: "u"}, To: Ref{Name: "UnitID"}}}
	if got := mappingFindings(m); got != nil {
		t.Errorf("complete mapping: got %+v", got)
	}
}
