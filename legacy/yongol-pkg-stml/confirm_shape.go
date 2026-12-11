//ff:func feature=stml type=rule control=selection
//ff:what confirmShape — 확인 선언 하나의 모양을 본다(행동이면 문구, dialog면 빈 값·type-match와 그 짝)
package stml

import "fmt"

// confirmShape checks one data-confirm. On an action element it is the
// message, so it must not be empty or "type-match". On a <dialog> the
// value is empty or "type-match"; a type-match dialog needs data-match and
// exactly one data-confirm-input, and data-match needs type-match.
func confirmShape(el *Element) []finding {
	c := el.Confirm
	switch {
	case el.Action != nil && (c.Message == "" || c.TypeMatch):
		return []finding{{Pos: c.Pos, Message: "data-confirm on an action holds the confirmation message", Advice: "Write the message, or use a <dialog data-confirm> inside the action"}}
	case el.Tag != "dialog":
		return nil
	case c.Message != "" && !c.TypeMatch:
		return []finding{{Pos: c.Pos, Message: fmt.Sprintf("data-confirm %q on a dialog is not read; the dialog content is the message", c.Message), Advice: `Leave it empty, or write "type-match"`}}
	case c.TypeMatch && (el.Match == nil || countConfirmInputs(el) != 1):
		return []finding{{Pos: c.Pos, Message: "a type-match dialog needs data-match and exactly one data-confirm-input", Advice: "Add data-match=\"<source>\" and one <input data-confirm-input>"}}
	case !c.TypeMatch && el.Match != nil:
		return []finding{{Pos: el.Match.Pos, Message: "data-match is read only by a type-match dialog", Advice: `Write data-confirm="type-match"`}}
	default:
		return nil
	}
}
