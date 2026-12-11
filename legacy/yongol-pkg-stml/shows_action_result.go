//ff:func feature=stml type=util control=sequence
//ff:what showsActionResult — 요소가 action 성공 문구(data-on-success) 자신이거나 그 안에 있는가(그 bind는 action 2xx 응답을 읽는다)
package stml

// showsActionResult reports whether v's element is a data-on-success
// message of an action or sits inside one: a data-bind there reads the
// action's 2xx response ("Sent to {email}", "{revoked_count} signed out").
func showsActionResult(v visit) bool {
	if v.El.Scope.Action == "" {
		return false
	}
	return v.El.OnSuccess || hasAncestor(v.Anc, func(a *Element) bool { return a.OnSuccess })
}
