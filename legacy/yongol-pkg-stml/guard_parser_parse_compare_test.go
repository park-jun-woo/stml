//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseCompare — 연산자와 값을 읽고 소수(정수 . 정수)는 다시 이어 붙이며, 문자열은 Quoted
package stml

import (
	"encoding/json"
	"testing"
)

func TestGuardParserParseCompare(t *testing.T) {
	ref := Source{Kind: SourceField, Name: "n"}
	cases := []struct {
		text    string
		want    *GuardExpr
		next    guardTokKind
		wantErr string
	}{
		{"n > 2.5", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: ">", Value: "2.5"}, tokEOF, ""},
		{"n <= -3.25 && x", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "<=", Value: "-3.25"}, tokAnd, ""},
		{"n = 2", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "2"}, tokEOF, ""},
		{"n = open", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "open"}, tokEOF, ""},
		{"n = x.5", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "x"}, tokDot, ""},
		{"n = 2.x", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "2"}, tokDot, ""},
		{"n = 2.", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "2"}, tokDot, ""},
		{"n != '2'.5", &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "!=", Value: "2", Quoted: true}, tokDot, ""},
		{`n = "3"`, &GuardExpr{Kind: GuardCompare, Ref: ref, Op: "=", Value: "3", Quoted: true}, tokEOF, ""},
		{"n =", nil, tokEOF, `expected a value after "="`},
		{"n >= (", nil, tokLParen, `expected a value after ">="`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, pos: 1}
		got, err := p.parseCompare(ref)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr || p.peek().kind != c.next {
			t.Errorf("parseCompare(%q) = %s, %q, next %v; want %s, %q, next %v", c.text, gotJSON, gotErr, p.peek().kind, wantJSON, c.wantErr, c.next)
		}
	}
}
