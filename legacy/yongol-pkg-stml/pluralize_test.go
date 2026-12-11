//ff:func feature=stml type=test control=iteration dimension=1
//ff:what pluralize — s·sh·ch·x·z 뒤는 es, 그 밖은 s(레거시 naivePluralize와 같은 결과, 빈 문자열만 다름)
package stml

import "testing"

func TestPluralize(t *testing.T) {
	rows := []struct{ in, want string }{
		{"post", "posts"},
		{"bus", "buses"},
		{"dish", "dishes"},
		{"church", "churches"},
		{"box", "boxes"},
		{"quiz", "quizes"}, // naive, as the legacy rule
		{"unit-info", "unit-infos"},
		{"", "s"}, // legacy naivePluralize returns "" here
	}
	for _, r := range rows {
		if got := pluralize(r.in); got != r.want {
			t.Errorf("pluralize(%q) = %q, want %q", r.in, got, r.want)
		}
	}
}
