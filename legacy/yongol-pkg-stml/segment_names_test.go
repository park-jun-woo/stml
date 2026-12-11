//ff:func feature=stml type=test control=sequence
//ff:what segmentNames — 필수·선택 마디 이름의 집합(? 없이)
package stml

import (
	"maps"
	"testing"
)

func TestSegmentNames(t *testing.T) {
	got := segmentNames("/a/:A/b/:T?")
	if !maps.Equal(got, map[string]bool{"A": true, "T": true}) {
		t.Errorf("got %v", got)
	}
	if got := segmentNames("/a"); got == nil || len(got) != 0 {
		t.Errorf("no segments: got %v", got)
	}
}
