//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingSegment — route.* 불가, 없는 마디, 이름 있는 마디, 생략형(필수 마디 하나/둘/없음)의 결과와 이유
package stml

import "testing"

func TestBindingSegment(t *testing.T) {
	two := []RouteSegment{{Name: "BuildingID"}, {Name: "UnitID"}, {Name: "PhotoID", Optional: true}}
	one := []RouteSegment{{Name: "id"}, {Name: "tab", Optional: true}}
	item := Source{Kind: SourceItem, Name: "id"}
	rows := []struct {
		name        string
		b           Binding
		segs        []RouteSegment
		routeSource bool
		seg, msg    string
	}{
		{"route.* without own route", Binding{From: Source{Kind: SourceRoute, Name: "X"}, To: Ref{Name: "id"}}, one, false, "", "route.X has no route here (layouts and the sitemap render on every page)"},
		{"route.* with own route", Binding{From: Source{Kind: SourceRoute, Name: "X"}, To: Ref{Name: "id"}}, one, true, "id", ""},
		{"named segment missing", Binding{From: item, To: Ref{Name: "nope"}}, two, true, "", ":nope is not a segment of the target route"},
		{"named optional segment", Binding{From: item, To: Ref{Name: "PhotoID"}}, two, true, "PhotoID", ""},
		{"elided, one required", Binding{From: item}, one, true, "id", ""},
		{"elided, two required", Binding{From: item}, two, true, "", "the short form needs exactly one required segment, the target has 2"},
		{"elided, none", Binding{From: item}, nil, true, "", "the short form needs exactly one required segment, the target has 0"},
	}
	for _, r := range rows {
		seg, msg := bindingSegment(r.b, r.segs, r.routeSource)
		if seg != r.seg || msg != r.msg {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", r.name, seg, msg, r.seg, r.msg)
		}
	}
}
