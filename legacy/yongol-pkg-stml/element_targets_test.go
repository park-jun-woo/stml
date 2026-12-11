//ff:func feature=stml type=test control=sequence
//ff:what elementTargets — data-link, data-nav, data-redirect 순서로 값, 없으면 nil
package stml

import (
	"slices"
	"testing"
)

func TestElementTargets(t *testing.T) {
	el := &Element{Link: &Ref{Name: "a"}, Nav: &Ref{Name: "/b"}, Redirect: &Ref{Name: "c"}}
	if got := elementTargets(el); !slices.Equal(got, []string{"a", "/b", "c"}) {
		t.Errorf("got %v", got)
	}
	if elementTargets(&Element{}) != nil {
		t.Error("no targets: want nil")
	}
}
