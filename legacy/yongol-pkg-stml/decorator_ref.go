//ff:func feature=stml type=parser control=sequence
//ff:what decorator.ref — 값 하나를 꼴 확인 후 Ref로 읽는다(빈 값·틀린 꼴은 STP-007)
package stml

import "fmt"

// ref reads a's value as one name of the given shape. An empty value or a
// value of the wrong shape is reported and yields nil.
func (d *decorator) ref(a Attr, valid func(string) bool, what string) *Ref {
	if a.Value == "" {
		d.report(a.Pos, CodeValue, fmt.Sprintf("%s needs %s", a.Name, what), "")
		return nil
	}
	if !valid(a.Value) {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("%s value %q is not %s", a.Name, a.Value, what), "")
		return nil
	}
	return &Ref{Name: a.Value, Pos: a.ValuePos}
}
