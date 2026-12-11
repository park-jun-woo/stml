//ff:func feature=stml type=test control=iteration dimension=1
//ff:what guardParser.lifecycleTail — "." 뒤 마지막 낱말이 생애주기 낱말일 때만 참(뒤에 "."가 더 오면 필드 경로)
package stml

import "testing"

func TestGuardParserLifecycleTail(t *testing.T) {
	cases := []struct {
		text string
		pos  int
		want bool
	}{
		{"units.empty", 1, true},
		{"Units.loading && x", 1, true},
		{"units.empty", 0, false},       // not at a dot
		{"units.(", 1, false},           // dot before something that is not a name
		{"units.empty.count", 1, false}, // field path continues
		{"units.count", 1, false},       // not a lifecycle keyword
		{"units.", 1, false},
	}
	for _, c := range cases {
		toks, _ := lexGuard(c.text)
		p := &guardParser{toks: toks, pos: c.pos}
		if got := p.lifecycleTail(); got != c.want || p.pos != c.pos {
			t.Errorf("lifecycleTail(%q at %d) = %v (pos %d), want %v", c.text, c.pos, got, p.pos, c.want)
		}
	}
}
