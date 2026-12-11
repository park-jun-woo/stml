//ff:func feature=stml type=test control=iteration dimension=1
//ff:what skipSpace — 스페이스·탭·\n·\r·\f를 건너뛰고, 다른 글자(세로 탭, 한글 포함)나 끝에서 멈춘다
package stml

import "testing"

func TestSkipSpace(t *testing.T) {
	cases := []struct {
		raw  string
		i    int
		want int
	}{
		{"a", 0, 0},
		{" \t\n\r\fa", 0, 5},
		{"a  b", 1, 3},
		{"   ", 0, 3},
		{"", 0, 0},
		{"ab", 5, 5},
		{"\va", 0, 0},
		{" 한", 0, 1},
	}
	for _, c := range cases {
		if got := skipSpace([]byte(c.raw), c.i); got != c.want {
			t.Errorf("skipSpace(%q, %d) = %d, want %d", c.raw, c.i, got, c.want)
		}
	}
}
