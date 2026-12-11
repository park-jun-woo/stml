//ff:func feature=stml type=test control=sequence
//ff:what Site.Page — 이름이 같은 페이지, 없으면 nil
package stml

import "testing"

func TestSitePage(t *testing.T) {
	home := &Page{Name: "home"}
	site := &Site{Pages: []*Page{{Name: "about"}, home}}
	if got := site.Page("home"); got != home {
		t.Errorf("home: got %+v", got)
	}
	if site.Page("ghost") != nil {
		t.Error("unknown: want nil")
	}
}
