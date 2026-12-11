//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lexGuardStep — 공백(EOF 표시)·문자열·기호·이름 토큰 하나를 읽고, 낯선 글자는 오류
package stml

import "testing"

func TestLexGuardStep(t *testing.T) {
	cases := []struct {
		s       string
		i       int
		want    guardToken
		next    int
		wantErr string
	}{
		{"a b", 1, guardToken{kind: tokEOF}, 2, ""},
		{"a　b", 1, guardToken{kind: tokEOF}, 4, ""},
		{"'x'", 0, guardToken{kind: tokString, text: "x", off: 0}, 3, ""},
		{`a="y z"`, 2, guardToken{kind: tokString, text: "y z", off: 2}, 7, ""},
		{"a>=1", 1, guardToken{kind: tokOp, text: ">=", off: 1}, 3, ""},
		{"a.b", 1, guardToken{kind: tokDot, text: ".", off: 1}, 2, ""},
		{"x 상태", 2, guardToken{kind: tokIdent, text: "상태", off: 2}, 8, ""},
		{"-3", 0, guardToken{kind: tokIdent, text: "-3", off: 0}, 2, ""},
		{"a # b", 2, guardToken{}, 0, `unexpected character '#'`},
		{"a+b", 1, guardToken{}, 0, `unexpected character '+'`},
	}
	for _, c := range cases {
		got, next, err := lexGuardStep(c.s, c.i)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got != c.want || next != c.next || gotErr != c.wantErr {
			t.Errorf("lexGuardStep(%q, %d) = %+v, %d, %q; want %+v, %d, %q", c.s, c.i, got, next, gotErr, c.want, c.next, c.wantErr)
		}
	}
}
