//ff:func feature=stml type=test control=iteration dimension=1
//ff:what accessText — 목적 없는 접근은 종류만, pending은 "pending:<용도>"로 적힌 꼴 그대로
package stml

import "testing"

func TestAccessText(t *testing.T) {
	rows := []struct {
		a    Access
		want string
	}{
		{Access{Kind: "auth"}, "auth"},
		{Access{Kind: "guest"}, "guest"},
		{Access{Kind: "pending", Purpose: "mfa"}, "pending:mfa"},
	}
	for _, r := range rows {
		if got := accessText(&r.a); got != r.want {
			t.Errorf("accessText(%+v) = %q, want %q", r.a, got, r.want)
		}
	}
}
