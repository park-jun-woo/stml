//ff:func feature=stml type=parser control=sequence
//ff:what blockParser.refKey — ctx 참조의 ["키"] 하나를 읽는다(빈 키·이스케이프는 오류)
package stml

import "strings"

// refKey reads one ["key"] of a ctx reference. The key is any text without
// '"' and '\': keys take no escapes, and an empty key is an error.
func (p *blockParser) refKey() (string, error) {
	open := p.i
	if !strings.HasPrefix(p.src[p.i:], `["`) {
		return "", p.fail(open, `a ctx key is written ["key"], got %s`, p.rest())
	}
	p.i += 2
	end := strings.IndexAny(p.src[p.i:], `"\`)
	if end < 0 {
		return "", p.fail(open, "the ctx key is not closed")
	}
	if p.src[p.i+end] == '\\' {
		return "", p.fail(p.i+end, "a ctx key takes no escapes")
	}
	key := p.src[p.i : p.i+end]
	if key == "" {
		return "", p.fail(open, "empty ctx key")
	}
	p.i += end + 1
	if p.peek() != ']' {
		return "", p.fail(p.i, `expected "]" after the ctx key, got %s`, p.rest())
	}
	p.i++
	return key, nil
}
