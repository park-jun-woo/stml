//ff:func feature=stml type=test control=iteration dimension=1
//ff:what kebabToCamel — "gallery-id" 를 "galleryId" 로 바꾸고 빈 조각(연속·끝의 -)은 버린다
package stml

import "testing"

func TestKebabToCamel(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"gallery-id", "galleryId"},
		{"id", "id"},
		{"", ""},
		{"a-b-c", "aBC"},
		{"a--b", "aB"},
		{"page-", "page"},
		{"x-1st", "x1st"},
	}
	for _, c := range cases {
		if got := kebabToCamel(c.in); got != c.want {
			t.Errorf("kebabToCamel(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
