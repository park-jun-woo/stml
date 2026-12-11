//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lexGuardIdent — 이름·열거 리터럴·수를 이름 글자가 끝나는 곳까지 읽는다
package stml

import "testing"

func TestLexGuardIdent(t *testing.T) {
	cases := []struct {
		s    string
		i    int
		want guardToken
		next int
	}{
		{"in_use-2 x", 0, guardToken{kind: tokIdent, text: "in_use-2", off: 0}, 8},
		{"a.b", 2, guardToken{kind: tokIdent, text: "b", off: 2}, 3},
		{"x=상태", 2, guardToken{kind: tokIdent, text: "상태", off: 2}, 8},
		{"2.5", 0, guardToken{kind: tokIdent, text: "2", off: 0}, 1},
	}
	for _, c := range cases {
		got, next, err := lexGuardIdent(c.s, c.i)
		if got != c.want || next != c.next || err != nil {
			t.Errorf("lexGuardIdent(%q, %d) = %+v, %d, %v; want %+v, %d", c.s, c.i, got, next, err, c.want, c.next)
		}
	}
}
