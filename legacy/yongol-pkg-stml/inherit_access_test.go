//ff:func feature=stml type=test control=sequence
//ff:what inheritAccess — 항목은 자기 접근 > 가장 가까운 상위 항목 > 물려받은 블록 접근, 접근 없는 페이지·페이지 아닌 항목은 기록 안 함
package stml

import "testing"

func TestInheritAccess(t *testing.T) {
	auth := &Access{Kind: "auth"}
	public := &Access{Kind: "public"}
	guest := &Access{Kind: "guest"}
	items := []*SitemapItem{
		{Page: &Ref{Name: "home"}},
		{Label: "Group", Access: public, Children: []*SitemapItem{
			{Page: &Ref{Name: "about"}},
			{Page: &Ref{Name: "login"}, Access: guest},
		}},
	}
	out := map[string]*Access{}
	inheritAccess(items, auth, out)
	if len(out) != 3 || out["home"] != auth || out["about"] != public || out["login"] != guest {
		t.Errorf("with block access: %v", out)
	}
	out = map[string]*Access{}
	inheritAccess(items, nil, out)
	if len(out) != 2 || out["home"] != nil || out["about"] != public || out["login"] != guest {
		t.Errorf("without block access: %v", out)
	}
}
