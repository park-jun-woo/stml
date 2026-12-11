//ff:func feature=stml type=test control=iteration dimension=1
//ff:what errorCaseRepeats — 이미 본 상태·코드·나머지 담당을 그 항목 위치에 진단하고 새 키는 seen에 넣는지 본다
package stml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestErrorCaseRepeats(t *testing.T) {
	at := func(l, c int) diagnostic.Pos { return diagnostic.Pos{Line: l, Col: c} }
	seen := map[string]bool{}
	steps := []struct {
		name string
		ec   *ErrorCase
		want []string // "line:col message"
	}{
		{"first case records all", &ErrorCase{Pos: at(1, 1), Matches: []ErrorMatch{{Status: 409, Pos: at(1, 5)}, {Status: 409, Code: "taken", Pos: at(1, 9)}}}, nil},
		{"same status again", &ErrorCase{Pos: at(2, 1), Matches: []ErrorMatch{{Status: 404, Pos: at(2, 5)}, {Status: 409, Pos: at(2, 9)}}}, []string{"2:9 the error case 409 is declared twice in this action"}},
		{"code again, first catch-all", &ErrorCase{Pos: at(3, 1), CatchAll: true, Matches: []ErrorMatch{{Status: 409, Code: "taken", Pos: at(3, 5)}}}, []string{"3:5 the error case 409:taken is declared twice in this action"}},
		{"second catch-all", &ErrorCase{Pos: at(4, 1), CatchAll: true}, []string{"4:1 the error case catch-all (valueless data-on-error) is declared twice in this action"}},
		{"repeat inside one case", &ErrorCase{Pos: at(5, 1), Matches: []ErrorMatch{{Status: 500, Pos: at(5, 5)}, {Status: 500, Pos: at(5, 9)}}}, []string{"5:9 the error case 500 is declared twice in this action"}},
	}
	for _, s := range steps {
		var got []string
		for _, f := range errorCaseRepeats(s.ec, seen) {
			got = append(got, fmt.Sprintf("%d:%d %s|%v", f.Pos.Line, f.Pos.Col, f.Message, f.Advice != ""))
		}
		if strings.Join(got, "\n") != strings.Join(s.want, "|true\n")+strings.Repeat("|true", min(1, len(s.want))) {
			t.Errorf("%s: errorCaseRepeats = %q, want %q (with advice)", s.name, got, s.want)
		}
	}
	for _, k := range []string{"409:", "409:taken", "404:", "*", "500:"} {
		if !seen[k] {
			t.Errorf("seen[%q] not recorded: %v", k, seen)
		}
	}
}
