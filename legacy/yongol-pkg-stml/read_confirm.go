//ff:func feature=stml type=parser control=sequence
//ff:what readConfirm — data-confirm(행동의 확인 문구, 또는 dialog의 type-match)을 읽는다
package stml

// readConfirm reads data-confirm. Its value is the message on an action
// element; on a <dialog> the value is empty or "type-match".
func readConfirm(d *decorator, el *Element, a Attr) {
	el.Confirm = &Confirm{Message: a.Value, TypeMatch: a.Value == "type-match", Pos: a.Pos}
}
