//ff:func feature=stml type=test control=iteration dimension=1
//ff:what uncarried — 페이지가 읽는 carry.<이름> 중 이 페이지로 넘겨지지 않는 것만 그 원천 위치에 진단하는지 본다
package stml

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestUncarried(t *testing.T) {
	at := func(l int) diagnostic.Pos { return diagnostic.Pos{Line: l, Col: 4} }
	p := &Page{Name: "done", Elements: []*Element{{Params: []Param{
		{Source: Source{Kind: SourceCarry, Name: "id", Pos: at(1)}},
		{Source: Source{Kind: SourceCarry, Name: "token", Pos: at(2)}},
		{Source: Source{Kind: SourceQuery, Name: "token", Pos: at(3)}},
	}}}}
	cases := []struct {
		name    string
		carried map[string]bool
		want    []diagnostic.Pos
	}{
		{"all carried", map[string]bool{"done\x00id": true, "done\x00token": true}, nil},
		{"token carried to another page", map[string]bool{"done\x00id": true, "other\x00token": true}, []diagnostic.Pos{at(2)}},
		{"nothing carried", nil, []diagnostic.Pos{at(1), at(2)}},
	}
	for _, c := range cases {
		var got []diagnostic.Pos
		for _, f := range uncarried(p, c.carried) {
			got = append(got, f.Pos)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%s: uncarried findings at %v, want %v", c.name, got, c.want)
		}
	}
	if got := uncarried(p, map[string]bool{"done\x00id": true}); len(got) != 1 || got[0].Message != `carry.token is read but no redirect to page "done" carries it` || got[0].Advice != `Add data-carry="token" to the outcome that redirects here` {
		t.Errorf("message: uncarried = %+v", got)
	}
}
