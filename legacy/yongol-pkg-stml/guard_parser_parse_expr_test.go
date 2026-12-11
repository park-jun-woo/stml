//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseExpr — term을 &&·|| 로 왼쪽 결합해 읽고, 어느 term의 오류든 그대로 돌려준다
package stml

import (
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuardParserParseExpr(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 1, Col: 1 + off} }
	ref := func(name string, off int) *GuardExpr {
		return &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: name, Pos: at(off)}}
	}
	cases := []struct {
		text    string
		want    *GuardExpr
		next    guardTokKind
		wantErr string
	}{
		{"a", ref("a", 0), tokEOF, ""},
		{"a && b || c", &GuardExpr{Kind: GuardBinary, Op: "||", Left: &GuardExpr{Kind: GuardBinary, Op: "&&", Left: ref("a", 0), Right: ref("b", 5)}, Right: ref("c", 10)}, tokEOF, ""},
		{"a || b )", &GuardExpr{Kind: GuardBinary, Op: "||", Left: ref("a", 0), Right: ref("b", 5)}, tokRParen, ""},
		{"&& a", nil, tokAnd, `expected a reference, got "&&"`},
		{"a && || b", nil, tokOr, `expected a reference, got "||"`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, at: at}
		got, err := p.parseExpr()
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr || p.peek().kind != c.next {
			t.Errorf("parseExpr(%q) = %s, %q, next %v; want %s, %q, next %v", c.text, gotJSON, gotErr, p.peek().kind, wantJSON, c.wantErr, c.next)
		}
	}
}
