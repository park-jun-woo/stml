//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.peek — 현재 토큰을 돌려주되 소비하지 않고, 끝을 지나면 EOF 토큰을 준다
package stml

import "testing"

func TestGuardParserPeek(t *testing.T) {
	toks, _ := lexGuard("a && b")
	cases := []struct {
		pos  int
		want guardToken
	}{
		{0, guardToken{kind: tokIdent, text: "a", off: 0}},
		{1, guardToken{kind: tokAnd, text: "&&", off: 2}},
		{3, guardToken{kind: tokEOF, off: 6}},
		{9, guardToken{kind: tokEOF, off: 6}},
	}
	for _, c := range cases {
		p := &guardParser{toks: toks, pos: c.pos}
		if got := p.peek(); got != c.want || p.pos != c.pos {
			t.Errorf("peek at %d = %+v (pos %d), want %+v", c.pos, got, p.pos, c.want)
		}
	}
}
