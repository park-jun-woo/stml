//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseAtom — 괄호 묶음, 참조 뒤 생애주기·비교·참 여부의 각 갈래와 참조 오류
package stml

import (
	"encoding/json"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestGuardParserParseAtom(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 1, Col: 1 + off} }
	field := func(name string, off int) Source { return Source{Kind: SourceField, Name: name, Pos: at(off)} }
	cases := []struct {
		text    string
		want    *GuardExpr
		wantErr string
	}{
		{"(a)", &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardTruthy, Ref: field("a", 1)}}, ""},
		{"units.empty", &GuardExpr{Kind: GuardLifecycle, Ref: field("units", 0), Lifecycle: "empty"}, ""},
		{"item.status != 'closed'", &GuardExpr{Kind: GuardCompare, Ref: Source{Kind: SourceItem, Name: "status", Pos: at(0)}, Op: "!=", Value: "closed", Quoted: true}, ""},
		{"owner.name && b", &GuardExpr{Kind: GuardTruthy, Ref: field("owner.name", 0)}, ""},
		{"'x'", nil, `expected a reference, got "x"`},
		{"a.(", nil, `expected a name after "."`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, at: at}
		got, err := p.parseAtom()
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr {
			t.Errorf("parseAtom(%q) = %s, %q; want %s, %q", c.text, gotJSON, gotErr, wantJSON, c.wantErr)
		}
	}
}
