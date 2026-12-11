//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.ref — 이름 하나를 값 위치와 함께 읽고, 빈 값은 속성 위치에, 모양이 틀린 값은 값 위치에 STP-007을 내고 nil
package stml

import (
	"fmt"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestRef(t *testing.T) {
	cases := []struct {
		value, name string
		want        []string
	}{
		{"GetA", "GetA", nil},
		{"", "", []string{"STP-007@1:7 data-fetch needs an operationId (PascalCase)"}},
		{"bad", "", []string{`STP-007@1:19 data-fetch value "bad" is not an operationId (PascalCase)`}},
	}
	for _, c := range cases {
		d := &decorator{kind: kindPage}
		a := Attr{Name: "data-fetch", Value: c.value, Pos: diagnostic.Pos{File: "p.html", Line: 1, Col: 7}, ValuePos: diagnostic.Pos{File: "p.html", Line: 1, Col: 19}}
		r := d.ref(a, isOpName, whatOp)
		var got []string
		for _, g := range d.diags {
			got = append(got, fmt.Sprintf("%s@%d:%d %s", g.Code, g.Line, g.Col, g.Message))
		}
		ok := (c.name == "" && r == nil) || (r != nil && r.Name == c.name && r.Pos == a.ValuePos)
		if !slices.Equal(got, c.want) || !ok {
			t.Errorf("%q: diags %v, want %v; ref %+v", c.value, got, c.want, r)
		}
	}
}
