//ff:func feature=stml type=test control=iteration dimension=1
//ff:what fieldKey — fieldset 경로와 필드 이름을 점으로 잇고 Scope.Group을 건드리지 않는지 본다
package stml

import "testing"

func TestFieldKey(t *testing.T) {
	group := make([]string, 2, 8)
	group[0], group[1] = "address", "lines"
	cases := []struct {
		name string
		el   *Element
		want string
	}{
		{"top level", &Element{Field: &Ref{Name: "email"}}, "email"},
		{"inside fieldsets", &Element{Field: &Ref{Name: "street"}, Scope: Scope{Group: group}}, "address.lines.street"},
	}
	for _, c := range cases {
		if got := fieldKey(c.el); got != c.want {
			t.Errorf("%s: fieldKey = %q, want %q", c.name, got, c.want)
		}
	}
	if spare := group[:3][2]; spare != "" {
		t.Errorf("fieldKey wrote %q into Scope.Group's spare capacity", spare)
	}
}
