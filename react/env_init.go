//ff:func feature=react type=generator control=sequence
//ff:what view.envInit — ctx["env"]["NAME"] 읽기를 import.meta.env.VITE_NAME Slot으로
package react

import "fmt"

// envInit returns the name base and Slot expression of ctx["env"]["NAME"]:
// the build flag VITE_NAME.
func (v *view) envInit(field string) (string, string, error) {
	if !isIdent("VITE_" + field) {
		return "", "", fmt.Errorf("%s: env name %q is not an identifier", v.component, field)
	}
	v.imp.add("../stml/runtime", "literal")
	return "env" + pascal(field), "literal(import.meta.env.VITE_" + field + " as string | undefined)", nil
}
