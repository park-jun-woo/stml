//ff:func feature=stml type=test control=sequence
//ff:what redirectPage — data-redirect 없음·고정 경로·모르는 이름은 nil, 있는 페이지 이름이면 그 페이지
package stml

import "testing"

func TestRedirectPage(t *testing.T) {
	home := &Page{Name: "home"}
	site := &Site{Pages: []*Page{home}}
	if redirectPage(site, &Element{}) != nil {
		t.Error("no redirect: want nil")
	}
	if redirectPage(site, &Element{Redirect: &Ref{Name: "/home"}}) != nil {
		t.Error("static path: want nil")
	}
	if got := redirectPage(site, &Element{Redirect: &Ref{Name: "home"}}); got != home {
		t.Errorf("page name: got %+v", got)
	}
	if redirectPage(site, &Element{Redirect: &Ref{Name: "ghost"}}) != nil {
		t.Error("unknown page: want nil")
	}
}
