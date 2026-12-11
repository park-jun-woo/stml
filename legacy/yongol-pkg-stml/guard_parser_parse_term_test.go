//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseTerm — "!"이 있으면 부정 노드로 감싸고 없으면 atom 그대로, atom 오류는 전한다
package stml

import (
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuardParserParseTerm(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 1, Col: 1 + off} }
	cases := []struct {
		text    string
		want    *GuardExpr
		wantErr string
	}{
		{"a", &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: "a", Pos: at(0)}}, ""},
		{"! a", &GuardExpr{Kind: GuardNot, Op: "!", Operand: &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: "a", Pos: at(2)}}}, ""},
		{"!!a", nil, `expected a reference, got "!"`},
		{"!)", nil, `expected a reference, got ")"`},
		{")", nil, `expected a reference, got ")"`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, at: at}
		got, err := p.parseTerm()
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr {
			t.Errorf("parseTerm(%q) = %s, %q; want %s, %q", c.text, gotJSON, gotErr, wantJSON, c.wantErr)
		}
	}
}
