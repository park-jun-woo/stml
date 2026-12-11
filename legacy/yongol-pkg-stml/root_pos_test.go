//ff:func feature=stml type=test control=sequence
//ff:what rootPos — 뿌리 요소가 있으면 그 '<' 위치, 없으면 파일만 있는 위치
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestRootPos(t *testing.T) {
	root := diagnostic.Pos{File: "a.html", Line: 3, Col: 2}
	if got := rootPos(&Page{File: "a.html", Elements: []*Element{{Pos: root}}}); got != root {
		t.Errorf("with root: got %+v", got)
	}
	if got := rootPos(&Page{File: "b.html"}); got != (diagnostic.Pos{File: "b.html"}) {
		t.Errorf("empty: got %+v", got)
	}
}
