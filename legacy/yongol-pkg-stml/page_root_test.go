//ff:func feature=stml type=test control=sequence
//ff:what Page.Root — 첫 최상위 요소, 요소가 없으면 nil
package stml

import "testing"

func TestPageRoot(t *testing.T) {
	root := &Element{Tag: "main"}
	p := &Page{Elements: []*Element{root, {Tag: "aside"}}}
	if p.Root() != root {
		t.Errorf("got %+v", p.Root())
	}
	if (&Page{}).Root() != nil {
		t.Error("empty page: want nil")
	}
}
