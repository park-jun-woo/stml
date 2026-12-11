//ff:func feature=stml type=test control=iteration dimension=1
//ff:what showsActionResult — action 밖은 거짓, action 안 data-on-success 자신·그 안은 참, action 안 다른 곳은 거짓
package stml

import "testing"

func TestShowsActionResult(t *testing.T) {
	page, diags := ParsePage("a.html", []byte(`<main><p data-on-success><span data-bind="email">x</span></p><form data-action="A"><p data-on-success><span data-bind="email">x</span></p><span>y</span></form></main>`))
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	var got []bool
	for _, v := range walkSite(&Site{Pages: []*Page{page}}) {
		got = append(got, showsActionResult(v))
	}
	want := []bool{false, false, false, false, true, true, false}
	if len(got) != len(want) {
		t.Fatalf("visits = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("visit %d = %v, want %v", i, got[i], want[i])
		}
	}
}
