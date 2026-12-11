//ff:type feature=stml type=model
//ff:what Confirm — data-confirm(확인 문구 또는 type-match 대화상자)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Confirm is a data-confirm declaration. On a data-action element its value
// is the confirmation message. On a <dialog> inside an action the dialog's
// content is the message, and "type-match" asks the user to type the value
// named by data-match into the data-confirm-input before submitting.
type Confirm struct {
	Message   string // the attribute value on an action element; "" on a dialog
	TypeMatch bool   // data-confirm="type-match" on a dialog
	Pos       diagnostic.Pos
}
