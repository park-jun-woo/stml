//ff:func feature=stml type=test control=sequence
//ff:what Site.Layout — 이름이 같은 레이아웃, 없으면 nil
package stml

import "testing"

func TestSiteLayout(t *testing.T) {
	app := &Layout{Name: "app"}
	site := &Site{Layouts: []*Layout{{Name: "admin"}, app}}
	if got := site.Layout("app"); got != app {
		t.Errorf("app: got %+v", got)
	}
	if site.Layout("ghost") != nil {
		t.Error("unknown: want nil")
	}
}
