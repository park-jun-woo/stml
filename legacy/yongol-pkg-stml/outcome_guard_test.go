//ff:func feature=stml type=test control=iteration dimension=1
//ff:what outcomeGuard — data-outcome이 없거나 "*"면 nil, 조건 분기면 그 조건을 돌려주는지 본다
package stml

import "testing"

func TestOutcomeGuard(t *testing.T) {
	g := &Guard{Raw: "status = 'ok'"}
	cases := []struct {
		name string
		el   *Element
		want *Guard
	}{
		{"no outcome", &Element{}, nil},
		{"default branch", &Element{Outcome: &Outcome{Default: true}}, nil},
		{"conditional branch", &Element{Outcome: &Outcome{When: g}}, g},
	}
	for _, c := range cases {
		if got := outcomeGuard(c.el); got != c.want {
			t.Errorf("%s: outcomeGuard = %v, want %v", c.name, got, c.want)
		}
	}
}
