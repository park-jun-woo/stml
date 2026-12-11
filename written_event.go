//ff:func feature=contract type=util control=iteration dimension=1
//ff:what writtenEvent — 컴포넌트가 키 쓰기 w를 한 data-out 이름(이벤트)과 그 계약 스키마(계약·이벤트가 없으면 nil)
package stml

// writtenEvent returns the data-out name of the component write w (the
// event) and its schema in contract c; a nil schema when c is nil or
// does not list the event.
func writtenEvent(c *Contract, w keyUse) (string, *Schema) {
	for _, e := range w.El.Out.Entries {
		if e.Value.Ref == w.Ref && c != nil {
			return e.Name, c.Events[e.Name]
		}
	}
	return "", nil
}
