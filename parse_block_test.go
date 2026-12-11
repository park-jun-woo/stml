//ff:func feature=stml type=test control=iteration dimension=1
//ff:what parseBlock — 바른 블록(참조, JSON 값, 중첩, 통째 참조)은 읽고, 틀린 블록(따옴표, 빈 블록, 끝 쉼표, 세 단계 키, 빈 키)은 STP-012 하나를 낸다
package stml

import (
	"testing"
)

func TestParseBlock(t *testing.T) {
	cases := []struct {
		value   string
		quote   byte
		entries int // -1: bare reference; -2: error
	}{
		{`{id: ctx["route"]["PostID"]}`, '\'', 1},
		{`{title: "Hi", n: 1, ok: true, x: null, tags: ["a", ctx["k"]], o: {a: 1.5}}`, '\'', 6},
		{`{이름: ctx["k"], a_b-c: -2}`, '\'', 2},
		{`ctx["post"]`, '\'', -1},
		{` { a : ctx["k"] } `, '\'', 1},
		{`{id: ctx["route"]["PostID"]}`, '"', -2},
		{`{}`, '\'', -2},
		{`{a: 1,}`, '\'', -2},
		{`{a: ctx["x"]["y"]["z"]}`, '\'', -2},
		{`{a: ctx[""]}`, '\'', -2},
		{`{a: 'x'}`, '\'', -2},
		{`{a: ctx["k"]} x`, '\'', -2},
	}
	for _, c := range cases {
		b, diags := parseBlock(Attr{Name: "data-in", Value: c.value, Quote: c.quote})
		got := -2
		if b != nil && b.Whole != nil {
			got = -1
		}
		if b != nil && b.Whole == nil {
			got = len(b.Entries)
		}
		if got != c.entries || (got == -2) != (len(diags) == 1 && diags[0].Code == CodeBlockSyntax) {
			t.Errorf("%s: got %d entries, diags %v; want %d", c.value, got, diags, c.entries)
		}
	}
}
