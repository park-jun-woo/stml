//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.parseLifecycle — "." 뒤 낱말을 생애주기로 읽고, 낱말이 없으면 오류
package stml

import (
	"encoding/json"
	"testing"
)

func TestGuardParserParseLifecycle(t *testing.T) {
	ref := Source{Kind: SourceOp, Op: "ListUnits"}
	cases := []struct {
		text    string
		want    *GuardExpr
		wantErr string
	}{
		{"ListUnits.loading", &GuardExpr{Kind: GuardLifecycle, Ref: ref, Lifecycle: "loading"}, ""},
		{"ListUnits.notfound || x", &GuardExpr{Kind: GuardLifecycle, Ref: ref, Lifecycle: "notfound"}, ""},
		{"ListUnits.(", nil, `expected a name after "."`},
		{"ListUnits.", nil, `expected a name after "."`},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, pos: 1}
		got, err := p.parseLifecycle(ref)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr {
			t.Errorf("parseLifecycle(%q) = %s, %q; want %s, %q", c.text, gotJSON, gotErr, wantJSON, c.wantErr)
		}
	}
}
