//ff:func feature=stml type=util control=sequence
//ff:what rolesConflict — data-roles가 있는데 data-access가 auth가 아닌가(역할은 로그인한 사용자에게만 있다)
package stml

// rolesConflict reports whether roles are declared together with an
// access other than auth: guests and pending tokens have no role.
func rolesConflict(roles []Ref, access *Access) bool {
	return len(roles) > 0 && access != nil && access.Kind != "auth"
}
