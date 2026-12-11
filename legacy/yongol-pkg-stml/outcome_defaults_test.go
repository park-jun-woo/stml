//ff:func feature=stml type=test control=iteration dimension=1
//ff:what outcomeDefaults — "*" 분기가 없으면 action에, 둘째부터의 "*" 분기마다, action 자체 data-redirect에 진단하는지 본다
package stml

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestOutcomeDefaults(t *testing.T) {
	at := func(l int) diagnostic.Pos { return diagnostic.Pos{Line: l, Col: 1} }
	d1, d2, d3 := &Element{Pos: at(2)}, &Element{Pos: at(3)}, &Element{Pos: at(4)}
	cases := []struct {
		name     string
		act      *Element
		defaults []*Element
		want     []diagnostic.Pos
		msgs     []string
	}{
		{"one default", &Element{Pos: at(1)}, []*Element{d1}, nil, nil},
		{"no default", &Element{Pos: at(1)}, nil, []diagnostic.Pos{at(1)}, []string{"the outcome branches have no \"*\" branch, so some responses go nowhere"}},
		{"three defaults and an action redirect", &Element{Pos: at(1), Redirect: &Ref{Name: "home", Pos: at(9)}}, []*Element{d1, d2, d3},
			[]diagnostic.Pos{at(3), at(4), at(9)},
			[]string{"a second \"*\" outcome branch", "a second \"*\" outcome branch", "data-redirect on an action that also has outcome branches"}},
	}
	for _, c := range cases {
		var got, want []string
		for _, f := range outcomeDefaults(c.act, c.defaults) {
			got = append(got, fmt.Sprintf("%v %s %v", f.Pos, f.Message, f.Advice != ""))
		}
		for i, p := range c.want {
			want = append(want, fmt.Sprintf("%v %s true", p, c.msgs[i]))
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: outcomeDefaults = %q, want %q", c.name, got, want)
		}
	}
}
