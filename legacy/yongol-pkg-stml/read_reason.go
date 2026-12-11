//ff:func feature=stml type=parser control=sequence
//ff:what readReason — data-reason(아일랜드가 STML로 표현하지 못한 이유)을 읽는다
package stml

// readReason reads data-reason, the stated reason an island exists.
func readReason(d *decorator, el *Element, a Attr) {
	if a.Value == "" {
		d.report(a.Pos, CodeValue, "data-reason needs the reason STML cannot express this", "")
		return
	}
	el.Reason = a.Value
}
