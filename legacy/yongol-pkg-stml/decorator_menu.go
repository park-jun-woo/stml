//ff:func feature=stml type=parser control=sequence
//ff:what decorator.menu — data-menu 값("false"면 메뉴에서 숨김, "true"·빈 값은 보임)을 읽는다
package stml

import "fmt"

// menu reads data-menu: "false" hides the entry from the menu; "true" or no
// value keeps it. Any other value is reported.
func (d *decorator) menu(a Attr) bool {
	if a.Value != "" && a.Value != "true" && a.Value != "false" {
		d.report(a.ValuePos, CodeValue, fmt.Sprintf("data-menu %q is not true or false", a.Value), `Write data-menu="false" to hide the entry`)
	}
	return a.Value != "false"
}
