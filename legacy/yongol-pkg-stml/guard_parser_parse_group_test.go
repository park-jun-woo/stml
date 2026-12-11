//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseGroup — "(" guard ")" 를 묶음 노드로 읽고, 안쪽 오류와 닫는 괄호 누락을 알린다
package stml

import (
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuardParserParseGroup(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 1, Col: 1 + off} }
	cases := []struct {
		text    string
		want    *GuardExpr
		next    guardTokKind
		wantErr string
	}{
		{"(a) && b", &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: "a", Pos: at(1)}}}, tokAnd, ""},
		{"((a))", &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: "a", Pos: at(2)}}}}, tokEOF, ""},
		{"(a", nil, tokEOF, `missing ")"`},
		{"(a b)", nil, tokIdent, `missing ")"`},
		{"()", nil, tokRParen, `expected a reference, got ")"`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, at: at}
		got, err := p.parseGroup()
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr || p.peek().kind != c.next {
			t.Errorf("parseGroup(%q) = %s, %q, next %v; want %s, %q, next %v", c.text, gotJSON, gotErr, p.peek().kind, wantJSON, c.wantErr, c.next)
		}
	}
}
