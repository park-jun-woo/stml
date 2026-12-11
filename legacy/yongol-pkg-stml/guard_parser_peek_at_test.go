//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.peekAt — n개 앞 토큰을 주고 끝을 지나면 마지막 EOF 토큰을 준다
package stml

import "testing"

func TestGuardParserPeekAt(t *testing.T) {
	toks, _ := lexGuard("a b")
	cases := []struct {
		pos, n int
		want   guardToken
	}{
		{0, 0, guardToken{kind: tokIdent, text: "a", off: 0}},
		{0, 1, guardToken{kind: tokIdent, text: "b", off: 2}},
		{1, 1, guardToken{kind: tokEOF, off: 3}},
		{1, 5, guardToken{kind: tokEOF, off: 3}},
	}
	for _, c := range cases {
		p := &guardParser{toks: toks, pos: c.pos}
		if got := p.peekAt(c.n); got != c.want {
			t.Errorf("peekAt(%d) at %d = %+v, want %+v", c.n, c.pos, got, c.want)
		}
	}
}
