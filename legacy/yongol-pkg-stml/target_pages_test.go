//ff:func feature=stml type=test control=sequence
//ff:what targetPages — 페이지 이름은 그 페이지, "/경로"는 경로가 맞는 페이지들, 없으면 nil
package stml

import "testing"

func TestTargetPages(t *testing.T) {
	site, _ := ParseDir(writeSite(t, map[string]string{
		"home.html": `<main data-route="/"></main>`,
		"unit.html": `<main data-route="/units/:id"></main>`,
	}))
	if got := targetPages(site, "home"); len(got) != 1 || got[0].Name != "home" {
		t.Errorf("home: got %v", got)
	}
	if got := targetPages(site, "/units/7"); len(got) != 1 || got[0].Name != "unit" {
		t.Errorf("/units/7: got %v", got)
	}
	if targetPages(site, "ghost") != nil || targetPages(site, "/nowhere") != nil {
		t.Error("unknown targets: want nil")
	}
}
