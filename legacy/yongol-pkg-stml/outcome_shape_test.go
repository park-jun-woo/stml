//ff:func feature=stml type=test control=iteration dimension=1
//ff:what outcomeShape — "*" 분기를 defaults에 모으고 data-redirect 없는 분기를 그 요소 위치에 진단하는지 본다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestOutcomeShape(t *testing.T) {
	pos := diagnostic.Pos{Line: 5, Col: 3}
	cases := []struct {
		name    string
		el      *Element
		collect bool
		finding bool
	}{
		{"default with redirect", &Element{Outcome: &Outcome{Default: true}, Redirect: &Ref{Name: "home"}}, true, false},
		{"default without redirect", &Element{Pos: pos, Outcome: &Outcome{Default: true}}, true, true},
		{"conditional with redirect", &Element{Outcome: &Outcome{When: &Guard{}}, Redirect: &Ref{Name: "next"}}, false, false},
		{"conditional without redirect", &Element{Pos: pos, Outcome: &Outcome{When: &Guard{}}}, false, true},
	}
	for _, c := range cases {
		var defaults []*Element
		got := outcomeShape(c.el, &defaults)
		if collected := len(defaults) == 1 && defaults[0] == c.el; collected != c.collect || len(defaults) > 1 {
			t.Errorf("%s: defaults = %v, want collected %v", c.name, defaults, c.collect)
		}
		if !c.finding && got != nil {
			t.Errorf("%s: outcomeShape = %v, want nil", c.name, got)
		}
		if c.finding && (len(got) != 1 || got[0].Pos != pos || got[0].Message != "an outcome branch has no data-redirect" || got[0].Advice == "") {
			t.Errorf("%s: outcomeShape = %v, want one finding at %v", c.name, got, pos)
		}
	}
}
