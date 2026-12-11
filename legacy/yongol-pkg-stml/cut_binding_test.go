//ff:func feature=stml type=test control=iteration dimension=1
//ff:what cutBinding — 화살표 앞뒤를 다듬어 자르고 각 조각의 속성 값 안 위치를 맞게 준다
package stml

import "testing"

func TestCutBinding(t *testing.T) {
	cases := []struct {
		p         piece
		arrow     string
		left      piece
		right     piece
		wantFound bool
	}{
		{piece{"a -> b", 5}, "->", piece{"a", 5}, piece{"b", 10}, true},
		{piece{"title<-  route.Id", 0}, "<-", piece{"title", 0}, piece{"route.Id", 9}, true},
		{piece{"a ->", 3}, "->", piece{"a", 3}, piece{"", 7}, true},
		// no arrow: the empty right part sits at the end of the item, never past it
		{piece{"item.id", 4}, "->", piece{"item.id", 4}, piece{"", 11}, false},
	}
	for _, c := range cases {
		left, right, found := cutBinding(c.p, c.arrow)
		if left != c.left || right != c.right || found != c.wantFound {
			t.Errorf("cutBinding(%+v, %q) = %+v, %+v, %v; want %+v, %+v, %v", c.p, c.arrow, left, right, found, c.left, c.right, c.wantFound)
		}
	}
}
