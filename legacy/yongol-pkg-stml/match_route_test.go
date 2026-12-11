//ff:func feature=stml type=test control=iteration dimension=1
//ff:what matchRoute — 글자 마디는 같아야, ":X"는 아무 마디, 끝의 ":X?"는 없어도 됨, 경로가 더 길면 안 맞음
package stml

import "testing"

func TestMatchRoute(t *testing.T) {
	rows := []struct {
		pattern, path string
		want          bool
	}{
		{"/", "/", true},
		{"/users", "/users", true},
		{"/users", "/users/", true},
		{"/users", "/posts", false},
		{"/users", "/users/7", false},
		{"/users/:id", "/users/7", true},
		{"/users/:id", "/users", false},
		{"/users/:id?", "/users", true},
		{"/users/:id?", "/users/7", true},
		{"/a/:x?/:y?", "/a", true},
		{"/a/:x?/b", "/a", false},
		{"/a/:x/:y?", "/a/1", true},
		{"/a/b", "/a/c", false},
	}
	for _, r := range rows {
		if got := matchRoute(r.pattern, r.path); got != r.want {
			t.Errorf("matchRoute(%q, %q) = %v, want %v", r.pattern, r.path, got, r.want)
		}
	}
}
