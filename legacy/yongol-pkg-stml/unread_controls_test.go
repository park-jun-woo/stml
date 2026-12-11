//ff:func feature=stml type=test control=iteration dimension=1
//ff:what unreadControls — <search> 안 data-param 중 대상 fetch가 읽지 않는 것만 그 값 위치에 진단하는지 본다
package stml

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestUnreadControls(t *testing.T) {
	at := func(l int) diagnostic.Pos { return diagnostic.Pos{Line: l, Col: 20} }
	search := &Element{Tag: "search", SearchFor: &Ref{Name: "ListUnits"}, Children: []Child{
		{Element: &Element{Tag: "input", QueryParam: &Ref{Name: "q", Pos: at(2)}}},
		{Element: &Element{Tag: "label", Children: []Child{{Element: &Element{Tag: "select", QueryParam: &Ref{Name: "status", Pos: at(3)}}}}}},
		{Element: &Element{Tag: "button"}},
	}}
	cases := []struct {
		name  string
		reads map[string]bool
		want  []diagnostic.Pos
	}{
		{"both read", map[string]bool{"q": true, "status": true}, nil},
		{"status unread", map[string]bool{"q": true}, []diagnostic.Pos{at(3)}},
		{"nothing read", nil, []diagnostic.Pos{at(2), at(3)}},
	}
	for _, c := range cases {
		var got []diagnostic.Pos
		for _, f := range unreadControls(search, c.reads) {
			got = append(got, f.Pos)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: unreadControls findings at %v, want %v", c.name, got, c.want)
		}
	}
	got := unreadControls(search, map[string]bool{"q": true})
	if len(got) != 1 || got[0].Message != `data-fetch "ListUnits" does not read query.status` || got[0].Advice != `Add data-param-<arg>="query.status" to the fetch, or remove the control` {
		t.Errorf("message: unreadControls = %+v", got)
	}
}
