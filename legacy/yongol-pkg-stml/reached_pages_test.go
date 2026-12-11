//ff:func feature=stml type=test control=sequence
//ff:what reachedPages — 뿌리에서 간선을 따라 닿는 페이지만(순환도 한 번)
package stml

import "testing"

func TestReachedPages(t *testing.T) {
	a, b, c, d := &Page{Name: "a"}, &Page{Name: "b"}, &Page{Name: "c"}, &Page{Name: "d"}
	got := reachedPages([]*Page{a}, map[*Page][]*Page{a: {b}, b: {c, a}, d: {a}})
	if len(got) != 3 || !got[a] || !got[b] || !got[c] || got[d] {
		t.Errorf("got %v", got)
	}
}
