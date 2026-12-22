//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what blockParser.ref — ctx 참조 ctx["k"] 또는 ctx["k"]["s"](최대 2단)를 읽는다
package stml

import "strings"

// ref reads ctx["k"] or ctx["k"]["s"]: one or two keys, no more.
func (p *blockParser) ref() (*CtxRef, error) {
	start := p.i
	if !strings.HasPrefix(p.src[p.i:], "ctx") {
		return nil, p.fail(start, `expected ctx["key"], got %s`, p.rest())
	}
	p.i += len("ctx")
	ref := &CtxRef{Pos: p.pos(start)}
	for p.peek() == '[' {
		if len(ref.Path) == 2 {
			return nil, p.fail(p.i, "a ctx reference goes two keys deep at most")
		}
		key, err := p.refKey()
		if err != nil {
			return nil, err
		}
		ref.Path = append(ref.Path, key)
	}
	if len(ref.Path) == 0 {
		return nil, p.fail(p.i, `ctx needs a key: ctx["key"]`)
	}
	return ref, nil
}
