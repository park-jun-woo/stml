//ff:func feature=stml type=test control=iteration dimension=1
//ff:what routeShape — 파라미터 이름을 지워 같은 URL에 맞는 패턴끼리 같아진다(필수 ":", 선택 ":?")
package stml

import "testing"

func TestRouteShape(t *testing.T) {
	rows := []struct{ in, want string }{
		{"/", "/"},
		{"/users", "/users"},
		{"/users/:id", "/users/:"},
		{"/users/:UserID/:tab?", "/users/:/:?"},
	}
	for _, r := range rows {
		if got := routeShape(r.in); got != r.want {
			t.Errorf("routeShape(%q) = %q, want %q", r.in, got, r.want)
		}
	}
	if routeShape("/users/:id") != routeShape("/users/:UserID") {
		t.Error("names must not matter")
	}
}
