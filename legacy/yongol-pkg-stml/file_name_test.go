//ff:func feature=stml type=test control=iteration dimension=1
//ff:what fileName — 폴더를 떼고 끝의 .html 하나만 뺀다(다른 확장자는 그대로)
package stml

import "testing"

func TestFileName(t *testing.T) {
	cases := []struct{ path, want string }{
		{"frontend/users.html", "users"},
		{"frontend/layouts/main.html", "main"},
		{"users.html", "users"},
		{"users", "users"},
		{"components/Chart.tsx", "Chart.tsx"},
		{"a/한글.html", "한글"},
		{"a.html.html", "a.html"},
		{"dir.html/page", "page"},
	}
	for _, c := range cases {
		if got := fileName(c.path); got != c.want {
			t.Errorf("fileName(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}
