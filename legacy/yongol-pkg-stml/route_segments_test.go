//ff:func feature=stml type=test control=iteration dimension=1
//ff:what RouteSegments — ":Name"은 필수, ":Name?"은 선택, 글자 마디는 건너뛰고 이름 대소문자는 그대로
package stml

import (
	"slices"
	"testing"
)

func TestRouteSegments(t *testing.T) {
	rows := []struct {
		in   string
		want []RouteSegment
	}{
		{"/", nil},
		{"/users", nil},
		{"/unit-info/:BuildingID/:UnitID/:PhotoID?", []RouteSegment{{Name: "BuildingID"}, {Name: "UnitID"}, {Name: "PhotoID", Optional: true}}},
		{"/a/:id/edit/:tab?", []RouteSegment{{Name: "id"}, {Name: "tab", Optional: true}}},
	}
	for _, r := range rows {
		if got := RouteSegments(r.in); !slices.Equal(got, r.want) {
			t.Errorf("RouteSegments(%q) = %+v, want %+v", r.in, got, r.want)
		}
	}
}
