//ff:func feature=stml type=parser control=sequence
//ff:what decorator.marker — 값 없는 표시 속성인지 확인한다(값이 있으면 STP-007)
package stml

import "fmt"

// marker reads a valueless attribute (data-outlet, data-reauth, ...). An
// empty value counts as valueless, as in HTML boolean attributes.
func (d *decorator) marker(a Attr) bool {
	if a.Value != "" {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("%s takes no value", a.Name), "Write it bare: "+a.Name)
		return false
	}
	return true
}
