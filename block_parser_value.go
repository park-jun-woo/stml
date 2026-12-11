//ff:func feature=stml type=parser control=selection
//ff:what blockParser.value — 값 하나(중첩 객체, 배열, ctx 참조, JSON 스칼라)를 읽는다
package stml

import "strings"

// value reads one value: a nested object, an array, a ctx reference or a
// JSON scalar.
func (p *blockParser) value() (Value, error) {
	p.skipSpace()
	v := Value{Pos: p.pos(p.i)}
	var err error
	switch {
	case p.peek() == '{':
		p.i++
		v.Kind = ValueObject
		v.Object, err = p.object()
	case p.peek() == '[':
		p.i++
		v.Kind = ValueArray
		v.Array, err = p.array()
	case strings.HasPrefix(p.src[p.i:], "ctx"):
		v.Kind = ValueRef
		v.Ref, err = p.ref()
	default:
		v.Kind = ValueLiteral
		v.Literal, err = p.scalar()
	}
	return v, err
}
