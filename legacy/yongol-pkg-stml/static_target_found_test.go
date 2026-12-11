//ff:func feature=stml type=test control=iteration dimension=1
//ff:what staticTargetFound — "/"는 언제나, 그 밖은 어떤 페이지 경로(유도·data-route)에 맞을 때만
package stml

import "testing"

func TestStaticTargetFound(t *testing.T) {
	site := &Site{Pages: []*Page{
		{Name: "home"},
		{Name: "unit", Elements: []*Element{{Tag: "main", Route: &Ref{Name: "/units/:id/:tab?"}}}},
	}}
	rows := []struct {
		path string
		want bool
	}{
		{"/", true},
		{"/home", true},
		{"/units/7", true},
		{"/units/7/photos", true},
		{"/units", false},
		{"/ghost", false},
	}
	for _, r := range rows {
		if got := staticTargetFound(site, r.path); got != r.want {
			t.Errorf("staticTargetFound(%q) = %v, want %v", r.path, got, r.want)
		}
	}
	if !staticTargetFound(&Site{}, "/") || staticTargetFound(&Site{}, "/home") {
		t.Error("site without pages")
	}
}
