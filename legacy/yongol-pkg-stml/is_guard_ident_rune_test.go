//ff:func feature=stml type=test control=iteration dimension=1
//ff:what isGuardIdentRune — 글자·숫자(유니코드 포함)·_·- 만 조건식 이름 글자로 참
package stml

import "testing"

func TestIsGuardIdentRune(t *testing.T) {
	cases := []struct {
		r    rune
		want bool
	}{
		{'a', true}, {'Z', true}, {'상', true}, {'7', true}, {'٣', true}, {'_', true}, {'-', true},
		{'.', false}, {' ', false}, {'\'', false}, {'=', false}, {'$', false},
	}
	for _, c := range cases {
		if got := isGuardIdentRune(c.r); got != c.want {
			t.Errorf("isGuardIdentRune(%q) = %v, want %v", c.r, got, c.want)
		}
	}
}
