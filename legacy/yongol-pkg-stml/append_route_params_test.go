//ff:func feature=stml type=test control=iteration dimension=1
//ff:what appendRouteParams — 필수 단계는 fetch·options 요소만, 선택 단계는 action 요소만, route.* 중 처음 보는 이름만 덧붙인다
package stml

import (
	"slices"
	"testing"
)

func TestAppendRouteParams(t *testing.T) {
	route := func(n string) Param { return Param{Source: Source{Kind: SourceRoute, Name: n}} }
	item := Param{Source: Source{Kind: SourceItem, Name: "id"}}
	op := &Ref{Name: "Op"}
	rows := []struct {
		name     string
		el       Element
		optional bool
		want     []RouteSegment
	}{
		{"fetch required: other kinds, seen and repeated names skipped", Element{Fetch: op, Params: []Param{route("A"), item, route("Seen"), route("A")}}, false, []RouteSegment{{Name: "A"}}},
		{"options required", Element{Options: op, Params: []Param{route("B")}}, false, []RouteSegment{{Name: "B"}}},
		{"action does not count in the required pass", Element{Action: op, Params: []Param{route("C")}}, false, nil},
		{"action in the optional pass", Element{Action: op, Params: []Param{route("D")}}, true, []RouteSegment{{Name: "D", Optional: true}}},
		{"fetch does not count in the optional pass", Element{Fetch: op, Params: []Param{route("E")}}, true, nil},
	}
	for _, r := range rows {
		seen := map[string]bool{"Seen": true}
		got := appendRouteParams(nil, seen, &r.el, r.optional)
		if !slices.Equal(got, r.want) {
			t.Errorf("%s: got %+v, want %+v", r.name, got, r.want)
		}
		if len(r.want) > 0 && !seen[r.want[0].Name] {
			t.Errorf("%s: %s not marked seen", r.name, r.want[0].Name)
		}
	}
}
