//ff:func feature=stml type=test control=iteration dimension=1
//ff:what refSource — 첫 낱말로 이름공간·연산(대문자)·필드 경로를 가르고, 이름공간 뒤 이름이 없으면 오류
package stml

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestRefSource(t *testing.T) {
	pos := diagnostic.Pos{File: "p.html", Line: 2, Col: 9}
	cases := []struct {
		ref     string
		want    Source
		wantErr string
	}{
		{"me.role", Source{Kind: SourceMe, Name: "role", Pos: pos}, ""},
		{"env.beta", Source{Kind: SourceEnv, Name: "beta", Pos: pos}, ""},
		{"query.q", Source{Kind: SourceQuery, Name: "q", Pos: pos}, ""},
		{"route.BuildingID", Source{Kind: SourceRoute, Name: "BuildingID", Pos: pos}, ""},
		{"carry.token", Source{Kind: SourceCarry, Name: "token", Pos: pos}, ""},
		{"item.owner.name", Source{Kind: SourceItem, Name: "owner.name", Pos: pos}, ""},
		{"item", Source{}, `"item" needs a name after it, e.g. item.<name>`},
		{"ListUnits.total", Source{Kind: SourceOp, Op: "ListUnits", Name: "total", Pos: pos}, ""},
		{"ListUnits", Source{Kind: SourceOp, Op: "ListUnits", Pos: pos}, ""},
		{"Élan.x", Source{Kind: SourceOp, Op: "Élan", Name: "x", Pos: pos}, ""},
		{"units.count", Source{Kind: SourceField, Name: "units.count", Pos: pos}, ""},
		{"deposit", Source{Kind: SourceField, Name: "deposit", Pos: pos}, ""},
		{"_x", Source{Kind: SourceField, Name: "_x", Pos: pos}, ""},
	}
	for _, c := range cases {
		got, err := refSource(strings.Split(c.ref, "."), pos)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got != c.want || gotErr != c.wantErr {
			t.Errorf("refSource(%q) = %+v, %q; want %+v, %q", c.ref, got, gotErr, c.want, c.wantErr)
		}
	}
}
