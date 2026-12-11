//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseGuard — 조건식 전체를 구문 트리로 읽고(참조마다 원문 칸) 어휘·구문 오류와 남은 토큰을 값 안 바이트 위치와 함께 알린다
package stml

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestParseGuard(t *testing.T) {
	at := func(off int) diagnostic.Pos { return diagnostic.Pos{File: "p.html", Line: 3, Col: 10 + off} }
	cases := []struct {
		text    string
		want    *GuardExpr
		wantErr string
	}{
		{"deposit", &GuardExpr{Kind: GuardTruthy, Ref: Source{Kind: SourceField, Name: "deposit", Pos: at(0)}}, ""},
		{"me.role = 'admin' && !(Units.loading || n >= 2.5)", &GuardExpr{Kind: GuardBinary, Op: "&&",
			Left: &GuardExpr{Kind: GuardCompare, Ref: Source{Kind: SourceMe, Name: "role", Pos: at(0)}, Op: "=", Value: "admin", Quoted: true},
			Right: &GuardExpr{Kind: GuardNot, Op: "!", Operand: &GuardExpr{Kind: GuardGroup, Operand: &GuardExpr{Kind: GuardBinary, Op: "||",
				Left:  &GuardExpr{Kind: GuardLifecycle, Ref: Source{Kind: SourceOp, Op: "Units", Pos: at(23)}, Lifecycle: "loading"},
				Right: &GuardExpr{Kind: GuardCompare, Ref: Source{Kind: SourceField, Name: "n", Pos: at(40)}, Op: ">=", Value: "2.5"}}}}}, ""},
		{"a $ b", nil, `unexpected character '$'@2`},
		{"a & b", nil, "use && and || for logic@2"},
		{"s = 'x", nil, "unterminated string literal@4"},
		{"a &&", nil, `expected a reference, got ""@4`},
		{"(a || b", nil, `missing ")"@7`},
		{"a b", nil, `unexpected "b" after the condition@2`},
		{"a)", nil, `unexpected ")" after the condition@1`},
		{"route", nil, `"route" needs a name after it, e.g. route.<name>@0`},
	}
	for _, c := range cases {
		got, err := parseGuard(c.text, at)
		gotErr := ""
		if err != nil {
			gotErr = fmt.Sprintf("%s@%d", err, guardErrorOff(err))
		}
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(c.want)
		if string(gotJSON) != string(wantJSON) || gotErr != c.wantErr {
			t.Errorf("parseGuard(%q) = %s, %q; want %s, %q", c.text, gotJSON, gotErr, wantJSON, c.wantErr)
		}
	}
}
