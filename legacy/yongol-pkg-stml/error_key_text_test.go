//ff:func feature=stml type=test control=iteration dimension=1
//ff:what errorKeyText — 나머지 담당 키는 설명으로, 상태만인 키는 끝 콜론을 떼고, 코드 있는 키는 그대로 쓰는지 본다
package stml

import "testing"

func TestErrorKeyText(t *testing.T) {
	cases := []struct{ key, want string }{
		{"*", "catch-all (valueless data-on-error)"},
		{"409:", "409"},
		{"409:email_taken", "409:email_taken"},
	}
	for _, c := range cases {
		if got := errorKeyText(c.key); got != c.want {
			t.Errorf("errorKeyText(%q) = %q, want %q", c.key, got, c.want)
		}
	}
}
