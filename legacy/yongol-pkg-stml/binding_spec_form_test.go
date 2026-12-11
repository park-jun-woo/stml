//ff:func feature=stml type=test control=iteration dimension=1
//ff:what bindingSpec.form — 화살표 방향에 따라 "<to> <- <source>" 또는 "<source> -> <to>" 꼴을 보여 준다
package stml

import "testing"

func TestBindingSpecForm(t *testing.T) {
	cases := []struct {
		arrow string
		want  string
	}{
		{"<-", `"<to> <- <source>"`},
		{"->", `"<source> -> <to>"`},
	}
	for _, c := range cases {
		if got := (bindingSpec{arrow: c.arrow}).form(); got != c.want {
			t.Errorf("form(%q) = %s, want %s", c.arrow, got, c.want)
		}
	}
}
