//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readReason — data-reason은 섬이 있는 이유; 빈 값은 속성 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadReason(t *testing.T) {
	cases := []struct {
		value string
		want  []string
	}{
		{"chart drawing", nil},
		{"", []string{"STP-007@1:7"}},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(`<main data-reason="`+c.value+`">x</main>`))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || p.Elements[0].Reason != c.value {
			t.Errorf("%q: diags %v, want %v; reason %q", c.value, got, c.want, p.Elements[0].Reason)
		}
	}
}
