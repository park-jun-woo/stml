//ff:func feature=stml type=parser control=sequence
//ff:what blockParser.parse — 블록 하나({이름: 값, …} 또는 맨 ctx 참조)를 끝까지 읽는다. 빈 맨 위 블록과 뒤에 남은 글은 오류
package stml

import "strings"

// parse reads the whole value: an object block {name: value, ...} or a bare
// ctx reference. An empty top-level block and text after the block are
// errors.
func (p *blockParser) parse() (*Block, error) {
	p.skipSpace()
	start := p.i
	b := &Block{Pos: p.pos(start)}
	if p.peek() == '{' {
		p.i++
		entries, err := p.object()
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, p.fail(start, "empty block {}: write at least one name: value, or leave the attribute out")
		}
		b.Entries = entries
	} else {
		if !strings.HasPrefix(p.src[p.i:], "ctx") {
			return nil, p.fail(start, `a block is {name: value, ...} or a bare ctx["key"], got %s`, p.rest())
		}
		ref, err := p.ref()
		if err != nil {
			return nil, err
		}
		b.Whole = ref
	}
	p.skipSpace()
	if p.i < len(p.src) {
		return nil, p.fail(p.i, "unexpected %s after the block", p.rest())
	}
	return b, nil
}
