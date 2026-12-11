//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isSink — auth.token·refresh·pending·claims.<이름> 만 data-capture 저장소로 참
package stml

import "testing"

func TestIsSink(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"auth.token", true},
		{"auth.refresh", true},
		{"auth.pending", true},
		{"auth.claims.role", true},
		{"auth.claims", false},
		{"auth.claims.1x", false},
		{"auth.other", false},
		{"token", false},
		{"auth.token.x", false},
	}
	for _, c := range cases {
		if got := isSink(c.in); got != c.want {
			t.Errorf("isSink(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
