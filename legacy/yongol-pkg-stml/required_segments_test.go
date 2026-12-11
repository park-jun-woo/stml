//ff:func feature=stml type=test control=sequence
//ff:what requiredSegments — 선택 마디를 빼고 필수 마디 이름만 순서대로
package stml

import (
	"slices"
	"testing"
)

func TestRequiredSegments(t *testing.T) {
	segs := []RouteSegment{{Name: "A"}, {Name: "T", Optional: true}, {Name: "B"}}
	if got := requiredSegments(segs); !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("got %v", got)
	}
	if got := requiredSegments([]RouteSegment{{Name: "T", Optional: true}}); got != nil {
		t.Errorf("only optional: got %v", got)
	}
}
