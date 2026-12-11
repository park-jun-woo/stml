//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseRef — 점 이은 참조를 읽어 원천으로 나누고(첫 낱말 칸) 끝의 생애주기 낱말은 남긴다. 오류는 참조 첫머리 위치
package stml

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuardParserParseRef(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 4, Col: 7 + off} }
	cases := []struct {
		text    string
		want    Source
		next    guardTokKind
		wantErr string
	}{
		{"owner.address.city", Source{Kind: SourceField, Name: "owner.address.city", Pos: at(0)}, tokEOF, ""},
		{"  units.empty.count", Source{Kind: SourceField, Name: "units.empty.count", Pos: at(2)}, tokEOF, ""},
		{"ListUnits.total.loading", Source{Kind: SourceOp, Op: "ListUnits", Name: "total", Pos: at(0)}, tokDot, ""},
		{"units.empty", Source{Kind: SourceField, Name: "units", Pos: at(0)}, tokDot, ""},
		{"a.(", Source{Kind: SourceField, Name: "a", Pos: at(0)}, tokDot, ""},
		{"query.q = 1", Source{Kind: SourceQuery, Name: "q", Pos: at(0)}, tokOp, ""},
		{"(a)", Source{}, tokLParen, `expected a reference, got "("@0`},
		{"  me && x", Source{}, tokAnd, `"me" needs a name after it, e.g. me.<name>@2`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, at: at}
		got, err := p.parseRef()
		gotErr := ""
		if err != nil {
			gotErr = fmt.Sprintf("%s@%d", err, guardErrorOff(err))
		}
		if got != c.want || gotErr != c.wantErr || p.peek().kind != c.next {
			t.Errorf("parseRef(%q) = %+v, %q, next %v; want %+v, %q, next %v", c.text, got, gotErr, p.peek().kind, c.want, c.wantErr, c.next)
		}
	}
}
