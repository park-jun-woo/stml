//ff:func feature=stml type=test control=iteration dimension=1
//ff:what rolesConflict — data-roles가 있고 data-access가 auth 아닌 값일 때만 충돌인지 본다
package stml

import "testing"

func TestRolesConflict(t *testing.T) {
	roles := []Ref{{Name: "admin"}}
	cases := []struct {
		name   string
		roles  []Ref
		access *Access
		want   bool
	}{
		{"no roles", nil, &Access{Kind: "guest"}, false},
		{"roles without access", roles, nil, false},
		{"roles with auth", roles, &Access{Kind: "auth"}, false},
		{"roles with guest", roles, &Access{Kind: "guest"}, true},
		{"roles with public", roles, &Access{Kind: "public"}, true},
		{"roles with pending", roles, &Access{Kind: "pending", Purpose: "mfa"}, true},
	}
	for _, c := range cases {
		if got := rolesConflict(c.roles, c.access); got != c.want {
			t.Errorf("%s: rolesConflict = %v, want %v", c.name, got, c.want)
		}
	}
}
