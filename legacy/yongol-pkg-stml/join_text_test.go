//ff:func feature=stml type=test control=iteration dimension=1
//ff:what joinText — 공백 하나로 잇고, 빈 쪽은 다른 쪽을 그대로 돌려준다(끝 공백·이중 공백 없음)
package stml

import "testing"

func TestJoinText(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"", "", ""},
		{"", "b", "b"},
		{"a", "", "a"},
		{"a", "b", "a b"},
		{"이름", "변경", "이름 변경"},
		{"a b", "c", "a b c"},
	}
	for _, c := range cases {
		if got := joinText(c.a, c.b); got != c.want {
			t.Errorf("joinText(%q, %q) = %q, want %q", c.a, c.b, got, c.want)
		}
	}
}
