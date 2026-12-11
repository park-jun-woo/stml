//ff:func feature=stml type=parser control=sequence
//ff:what readLogout — data-logout(값 없음 = 클라이언트만, 값 = 서버 로그아웃 operationId)을 읽는다
package stml

// readLogout reads data-logout: valueless ends the session on the client
// only; a value names the server operation that ends it.
func readLogout(d *decorator, el *Element, a Attr) {
	if a.Value == "" {
		el.Logout = &Ref{Pos: a.Pos}
		return
	}
	el.Logout = d.ref(a, isOpName, "an operationId (PascalCase)")
}
