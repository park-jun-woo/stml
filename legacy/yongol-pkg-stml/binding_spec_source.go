//ff:func feature=stml type=parser control=sequence
//ff:what bindingSpec.source — 짝의 원천 쪽을 읽는다(이벤트 이름 또는 허용된 원천)
package stml

import (
	"fmt"
	"slices"
)

// source reads the from side of a mapping item: a bare event name for
// data-emit, otherwise a value source of the allowed kinds.
func (s bindingSpec) source(a Attr, from piece) (Source, error) {
	pos := posIn(a, from.off)
	if !slices.Contains(s.kinds, SourceEvent) {
		return parseSource(from.text, pos, s.kinds)
	}
	if !isIdent(from.text) {
		return Source{}, fmt.Errorf("%q is not an event name", from.text)
	}
	return Source{Kind: SourceEvent, Name: from.text, Pos: pos}, nil
}
