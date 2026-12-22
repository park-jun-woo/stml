//ff:func feature=stml type=parser control=sequence
//ff:what fileReader.readLogout — data-logout의 op 이름을 읽는다
package stml

// readLogout reads the op name of data-logout.
func (r *fileReader) readLogout(el *Element, a Attr) {
	el.Logout = &Ref{Name: a.Value, Pos: a.ValuePos}
}
