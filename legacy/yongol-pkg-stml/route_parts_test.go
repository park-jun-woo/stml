//ff:func feature=stml type=test control=iteration dimension=1
//ff:what routeParts — 앞뒤 "/"를 떼고 마디로 나눈다("/"와 ""는 빈 목록)
package stml

import (
	"slices"
	"testing"
)

func TestRouteParts(t *testing.T) {
	rows := []struct {
		in   string
		want []string
	}{
		{"/", nil},
		{"", nil},
		{"/users", []string{"users"}},
		{"/users/:id?/", []string{"users", ":id?"}},
		{"a/b", []string{"a", "b"}},
	}
	for _, r := range rows {
		if got := routeParts(r.in); !slices.Equal(got, r.want) || (got == nil) != (r.want == nil) {
			t.Errorf("routeParts(%q) = %#v, want %#v", r.in, got, r.want)
		}
	}
}
