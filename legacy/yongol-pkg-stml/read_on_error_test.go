//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readOnError — data-on-error: 값 없으면 나머지 전부, 값은 "<상태>[:<코드>]" 목록(400..599), 틀린 항목은 그 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadOnError(t *testing.T) {
	cases := []struct {
		attr     string
		catchAll bool
		want     []string
		matches  []string
	}{
		{`data-on-error`, true, nil, nil},
		{`data-on-error="409  409:email_taken bad 300 500"`, false, []string{"STP-007@1:40", "STP-007@1:44"}, []string{"409:@19", "409:email_taken@24", "500:@48"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<p `+c.attr+`>x</p>`))
		var got, matches []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		ec := p.Elements[0].OnError
		for _, m := range ec.Matches {
			matches = append(matches, fmt.Sprintf("%d:%s@%d", m.Status, m.Code, m.Pos.Col))
		}
		if !slices.Equal(got, c.want) || ec.CatchAll != c.catchAll || ec.Pos.Col != 4 || !slices.Equal(matches, c.matches) {
			t.Errorf("%s: diags %v, want %v; case %+v %v", c.attr, got, c.want, ec, matches)
		}
	}
}
