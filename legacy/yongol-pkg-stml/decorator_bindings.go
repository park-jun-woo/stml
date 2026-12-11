//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what decorator.bindings — 쉼표로 나눈 짝 목록을 읽는다(틀린 항목은 STP-007로 알리고 뺀다)
package stml

import "fmt"

// bindings reads a's value as comma-separated items of spec. A bad item is
// reported at its own position and left out.
func (d *decorator) bindings(a Attr, spec bindingSpec) []Binding {
	var out []Binding
	for _, p := range splitPieces(a.Value, ",") {
		b, err := spec.read(a, p)
		if err != nil {
			d.report(posIn(a, p.off), CodeValue, fmt.Sprintf("%s item %q: %s", a.Name, p.text, err), "Items are comma-separated "+spec.form())
			continue
		}
		out = append(out, b)
	}
	return out
}
