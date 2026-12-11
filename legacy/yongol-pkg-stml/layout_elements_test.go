//ff:func feature=stml type=test control=iteration dimension=1
//ff:what layoutElements — 레이아웃의 모든 요소를 문서 순서(뿌리, 자손 깊이 우선)로
package stml

import "testing"

func TestLayoutElements(t *testing.T) {
	src := `<header><nav><a data-nav="home">H</a><a data-nav="about">A</a></nav><slot data-outlet></slot></header>`
	l, diags := ParseLayout("layouts/app.html", []byte(src))
	if len(diags) > 0 {
		t.Fatalf("parse: %v", diags)
	}
	var tags string
	for _, el := range layoutElements(l) {
		tags += el.Tag + " "
	}
	if tags != "header nav a a slot " {
		t.Errorf("got %q", tags)
	}
	if layoutElements(&Layout{}) != nil {
		t.Error("empty layout: want nil")
	}
}
