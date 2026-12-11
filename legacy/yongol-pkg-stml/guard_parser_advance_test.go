//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.advance — 현재 토큰을 돌려주고 한 칸 넘어가며, 끝에서는 EOF를 거듭 준다
package stml

import "testing"

func TestGuardParserAdvance(t *testing.T) {
	toks, _ := lexGuard("!a")
	p := &guardParser{toks: toks}
	want := []guardToken{
		{kind: tokNot, text: "!", off: 0},
		{kind: tokIdent, text: "a", off: 1},
		{kind: tokEOF, off: 2},
		{kind: tokEOF, off: 2},
	}
	for i, w := range want {
		if got := p.advance(); got != w || p.pos != i+1 {
			t.Errorf("advance #%d = %+v (pos %d), want %+v (pos %d)", i, got, p.pos, w, i+1)
		}
	}
}
