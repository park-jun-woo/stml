//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lexGuardSymbol — 두 글자·한 글자 연산자, 괄호, 점을 읽고 홑 & | 는 거부한다
package stml

import "testing"

func TestLexGuardSymbol(t *testing.T) {
	cases := []struct {
		s       string
		i       int
		want    guardToken
		next    int
		wantErr string
	}{
		{"a&&b", 1, guardToken{kind: tokAnd, text: "&&", off: 1}, 3, ""},
		{"||", 0, guardToken{kind: tokOr, text: "||", off: 0}, 2, ""},
		{"a!=b", 1, guardToken{kind: tokOp, text: "!=", off: 1}, 3, ""},
		{">=1", 0, guardToken{kind: tokOp, text: ">=", off: 0}, 2, ""},
		{"<=1", 0, guardToken{kind: tokOp, text: "<=", off: 0}, 2, ""},
		{"a&b", 1, guardToken{}, 0, "use && and || for logic"},
		{"|", 0, guardToken{}, 0, "use && and || for logic"},
		{"a==b", 1, guardToken{}, 0, "equality is a single = (status=draft)"},
		{"!a", 0, guardToken{kind: tokNot, text: "!", off: 0}, 1, ""},
		{"!", 0, guardToken{kind: tokNot, text: "!", off: 0}, 1, ""},
		{"(a", 0, guardToken{kind: tokLParen, text: "(", off: 0}, 1, ""},
		{"a)", 1, guardToken{kind: tokRParen, text: ")", off: 1}, 2, ""},
		{"a.b", 1, guardToken{kind: tokDot, text: ".", off: 1}, 2, ""},
		{"a=b", 1, guardToken{kind: tokOp, text: "=", off: 1}, 2, ""},
		{"a>", 1, guardToken{kind: tokOp, text: ">", off: 1}, 2, ""},
		{"a<b", 1, guardToken{kind: tokOp, text: "<", off: 1}, 2, ""},
	}
	for _, c := range cases {
		got, next, err := lexGuardSymbol(c.s, c.i)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got != c.want || next != c.next || gotErr != c.wantErr {
			t.Errorf("lexGuardSymbol(%q, %d) = %+v, %d, %q; want %+v, %d, %q", c.s, c.i, got, next, gotErr, c.want, c.next, c.wantErr)
		}
	}
}
