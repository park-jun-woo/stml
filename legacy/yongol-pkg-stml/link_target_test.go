//ff:func feature=stml type=test control=sequence
//ff:what linkTarget — data-link이 없으면 nil, 있는 페이지 이름이면 그 페이지, 모르는 이름이면 nil
package stml

import "testing"

func TestLinkTarget(t *testing.T) {
	home := &Page{Name: "home"}
	site := &Site{Pages: []*Page{{Name: "about"}, home}}
	if linkTarget(site, &Element{}) != nil {
		t.Error("no data-link: want nil")
	}
	if got := linkTarget(site, &Element{Link: &Ref{Name: "home"}}); got != home {
		t.Errorf("home: got %+v", got)
	}
	if linkTarget(site, &Element{Link: &Ref{Name: "ghost"}}) != nil {
		t.Error("unknown page: want nil")
	}
}
