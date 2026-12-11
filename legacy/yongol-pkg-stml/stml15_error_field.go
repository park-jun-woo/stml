//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what stml15ErrorField — data-error-field가 같은 action의 data-field를 가리키는가
package stml

import "fmt"

// stml15ErrorField reports a data-error-field naming no data-field of the
// same action: the message could not be shown at an input.
func stml15ErrorField(site *Site) []finding {
	var out []finding
	for _, v := range pageActions(site) {
		parts := actionParts(v.El)
		fields := map[string]bool{}
		for _, el := range parts {
			if el.Field != nil {
				fields[el.Field.Name] = true
			}
		}
		for _, el := range parts {
			if el.ErrorField != nil && !fields[el.ErrorField.Name] {
				out = append(out, finding{Pos: el.ErrorField.Pos, Message: fmt.Sprintf("data-error-field %q is not a data-field of action %q", el.ErrorField.Name, v.El.Action.Name), Advice: "Name an input of this form"})
			}
		}
	}
	return out
}
