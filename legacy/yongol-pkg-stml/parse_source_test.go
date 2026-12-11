//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseSource — 따옴표 리터럴·정수·점 참조를 원천으로 읽고, 원천 꼴이 아니거나 허용되지 않은 종류면 오류
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestParseSource(t *testing.T) {
	pos := diagnostic.Pos{File: "p.html", Line: 5, Col: 3}
	all := []SourceKind{SourceLiteral, SourceRoute, SourceItem, SourceField, SourceOp}
	routeOnly := []SourceKind{SourceRoute}
	cases := []struct {
		text    string
		kinds   []SourceKind
		want    Source
		wantErr string
	}{
		{"'office'", all, Source{Kind: SourceLiteral, Name: "office", Pos: pos}, ""},
		{"''", all, Source{Kind: SourceLiteral, Name: "", Pos: pos}, ""},
		{"42", all, Source{Kind: SourceLiteral, Name: "42", Pos: pos}, ""},
		{"-3", all, Source{Kind: SourceLiteral, Name: "-3", Pos: pos}, ""},
		{"route.Id", all, Source{Kind: SourceRoute, Name: "Id", Pos: pos}, ""},
		{"item.owner.id", all, Source{Kind: SourceItem, Name: "owner.id", Pos: pos}, ""},
		{"GetUnit.name", all, Source{Kind: SourceOp, Op: "GetUnit", Name: "name", Pos: pos}, ""},
		{"deposit", all, Source{Kind: SourceField, Name: "deposit", Pos: pos}, ""},
		{"'", all, Source{}, `"'" is not a source`},
		{"a b", all, Source{}, `"a b" is not a source`},
		{"2.5", all, Source{}, `"2.5" is not a source`},
		{"route", all, Source{}, `"route" needs a name after it, e.g. route.<name>`},
		{"'x'", routeOnly, Source{Kind: SourceLiteral, Name: "x", Pos: pos}, `a literal source ("'x'") is not allowed here; use route.<Name>`},
		{"deposit", routeOnly, Source{Kind: SourceField, Name: "deposit", Pos: pos}, `a field source ("deposit") is not allowed here; use route.<Name>`},
	}
	for _, c := range cases {
		got, err := parseSource(c.text, pos, c.kinds)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got != c.want || gotErr != c.wantErr {
			t.Errorf("parseSource(%q) = %+v, %q; want %+v, %q", c.text, got, gotErr, c.want, c.wantErr)
		}
	}
}
