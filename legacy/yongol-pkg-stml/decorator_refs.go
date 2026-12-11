//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.refs — 구분자로 나눈 이름 목록을 위치와 함께 읽는다(빈 항목·틀린 꼴은 STP-007)
package stml

import "fmt"

// refs reads a's value as a list of names of the given shape separated by
// sep ("" for whitespace). Bad items are reported and left out.
func (d *decorator) refs(a Attr, sep string, valid func(string) bool, what string) []Ref {
	var out []Ref
	pieces := splitPieces(a.Value, sep)
	if len(pieces) == 0 {
		d.report(a.Pos, CodeValue, fmt.Sprintf("%s needs %s", a.Name, what), "")
	}
	for _, p := range pieces {
		if !valid(p.text) {
			d.report(posIn(a, p.off), CodeValue, fmt.Sprintf("%s item %q is not %s", a.Name, p.text, what), "")
			continue
		}
		out = append(out, Ref{Name: p.text, Pos: posIn(a, p.off)})
	}
	return out
}
