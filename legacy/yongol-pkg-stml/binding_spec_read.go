//ff:func feature=stml type=parser control=sequence
//ff:what bindingSpec.read — 짝 항목 하나를 Binding으로 읽는다(화살표·원천·대상 꼴 확인)
package stml

import (
	"errors"
	"fmt"
	"strings"
)

// read parses one item of a mapping attribute.
func (s bindingSpec) read(a Attr, p piece) (Binding, error) {
	left, right, found := cutBinding(p, s.arrow)
	from, to := left, right
	if s.arrow == "<-" {
		from, to = right, left
	}
	if !found && !s.optionalTo {
		return Binding{}, fmt.Errorf("write it as %s", s.form())
	}
	if strings.Contains(right.text, "->") || strings.Contains(right.text, "<-") {
		return Binding{}, errors.New("has more than one arrow")
	}
	src, err := s.source(a, from)
	if err != nil {
		return Binding{}, err
	}
	if found && !s.to(to.text) {
		return Binding{}, fmt.Errorf("%q is not %s", to.text, s.toWhat)
	}
	return Binding{From: src, To: Ref{Name: to.text, Pos: posIn(a, to.off)}}, nil
}
