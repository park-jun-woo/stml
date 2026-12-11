//ff:func feature=stml type=test control=iteration dimension=1
//ff:what unreadStrips — data-strip-query 이름 중 페이지가 읽지 않는 것만 그 이름 위치에 진단하는지 본다
package stml

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestUnreadStrips(t *testing.T) {
	p1, p2 := diagnostic.Pos{Line: 1, Col: 30}, diagnostic.Pos{Line: 1, Col: 36}
	el := &Element{StripQuery: []Ref{{Name: "token", Pos: p1}, {Name: "code", Pos: p2}}}
	cases := []struct {
		name  string
		reads map[string]bool
		want  []diagnostic.Pos
	}{
		{"both read", map[string]bool{"token": true, "code": true}, nil},
		{"code unread", map[string]bool{"token": true}, []diagnostic.Pos{p2}},
		{"nothing read", nil, []diagnostic.Pos{p1, p2}},
	}
	for _, c := range cases {
		var got []diagnostic.Pos
		for _, f := range unreadStrips(el, c.reads) {
			got = append(got, f.Pos)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: unreadStrips findings at %v, want %v", c.name, got, c.want)
		}
	}
	if got := unreadStrips(el, map[string]bool{"token": true}); len(got) != 1 || got[0].Message != `data-strip-query "code" is not a query this page reads` || got[0].Advice != "Name the query parameter the page reads (query.<name>)" {
		t.Errorf("message: unreadStrips = %+v", got)
	}
}
