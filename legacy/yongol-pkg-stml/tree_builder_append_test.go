//ff:func feature=stml type=test control=sequence
//ff:what treeBuilder.append — 열린 요소가 없으면 최상위에, 있으면 가장 안쪽 열린 요소의 내용 끝에 붙인다
package stml

import "testing"

func TestTreeBuilderAppend(t *testing.T) {
	b := &treeBuilder{file: "p.html"}
	b.append(Child{Text: "top"})
	outer := &Element{Tag: "main"}
	inner := &Element{Tag: "p"}
	b.stack = []*Element{outer, inner}
	b.append(Child{Text: "one"})
	b.append(Child{Text: "two"})
	b.stack = b.stack[:1]
	b.append(Child{Text: "three"})
	if len(b.top) != 1 || b.top[0].Text != "top" {
		t.Errorf("top = %+v, want [top]", b.top)
	}
	if len(inner.Children) != 2 || inner.Children[0].Text != "one" || inner.Children[1].Text != "two" {
		t.Errorf("inner = %+v, want [one two]", inner.Children)
	}
	if len(outer.Children) != 1 || outer.Children[0].Text != "three" {
		t.Errorf("outer = %+v, want [three]", outer.Children)
	}
}
