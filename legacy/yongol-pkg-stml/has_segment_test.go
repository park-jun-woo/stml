//ff:func feature=stml type=test control=iteration dimension=1
//ff:what hasSegment — 이름이 같은 마디가 있는가(대소문자 구분, 선택 마디 포함)
package stml

import "testing"

func TestHasSegment(t *testing.T) {
	segs := []RouteSegment{{Name: "id"}, {Name: "Tab", Optional: true}}
	rows := []struct {
		name string
		want bool
	}{
		{"id", true}, {"Tab", true}, {"tab", false}, {"ID", false},
	}
	for _, r := range rows {
		if got := hasSegment(segs, r.name); got != r.want {
			t.Errorf("hasSegment(%q) = %v, want %v", r.name, got, r.want)
		}
	}
	if hasSegment(nil, "id") {
		t.Error("no segments: want false")
	}
}
