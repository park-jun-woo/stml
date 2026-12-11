//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lexGuard — 조건식을 바이트 위치 붙은 토큰으로 나누고(공백 건너뜀) EOF로 끝내며, 낯선 글자는 오류
package stml

import (
	"fmt"
	"testing"
)

func TestLexGuard(t *testing.T) {
	cases := []struct {
		s       string
		want    string
		wantErr string
	}{
		{"", "[{0  0}]", ""},
		{"a && b", "[{8 a 0} {1 && 2} {8 b 5} {0  6}]", ""},
		{" !(x.loading)", "[{3 ! 1} {4 ( 2} {8 x 3} {6 . 4} {8 loading 5} {5 ) 12} {0  13}]", ""},
		{"n >= 2.5 || s = 'a b'", "[{8 n 0} {7 >= 2} {8 2 5} {6 . 6} {8 5 7} {2 || 9} {8 s 12} {7 = 14} {9 a b 16} {0  21}]", ""},
		{"a $ b", "[]", `unexpected character '$'`},
		{"a & b", "[]", "use && and || for logic"},
		{"s = 'x", "[]", "unterminated string literal"},
	}
	for _, c := range cases {
		toks, err := lexGuard(c.s)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got := fmt.Sprint(toks); got != c.want || gotErr != c.wantErr {
			t.Errorf("lexGuard(%q) = %s, %q; want %s, %q", c.s, got, gotErr, c.want, c.wantErr)
		}
	}
}
