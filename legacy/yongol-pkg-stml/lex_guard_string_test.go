//ff:func feature=stml type=test control=iteration dimension=1
//ff:what lexGuardString — 같은 따옴표로 닫힌 문자열 리터럴을 따옴표 없이 읽고, 닫히지 않으면 오류
package stml

import "testing"

func TestLexGuardString(t *testing.T) {
	cases := []struct {
		s       string
		i       int
		want    guardToken
		next    int
		wantErr string
	}{
		{"'office'", 0, guardToken{kind: tokString, text: "office", off: 0}, 8, ""},
		{`s = "it's"`, 4, guardToken{kind: tokString, text: "it's", off: 4}, 10, ""},
		{`'say "hi"' x`, 0, guardToken{kind: tokString, text: `say "hi"`, off: 0}, 10, ""},
		{"''", 0, guardToken{kind: tokString, text: "", off: 0}, 2, ""},
		{"'open", 0, guardToken{}, 0, "unterminated string literal"},
		{`"a'`, 0, guardToken{}, 0, "unterminated string literal"},
	}
	for _, c := range cases {
		got, next, err := lexGuardString(c.s, c.i)
		gotErr := ""
		if err != nil {
			gotErr = err.Error()
		}
		if got != c.want || next != c.next || gotErr != c.wantErr {
			t.Errorf("lexGuardString(%q, %d) = %+v, %d, %q; want %+v, %d, %q", c.s, c.i, got, next, gotErr, c.want, c.next, c.wantErr)
		}
	}
}
