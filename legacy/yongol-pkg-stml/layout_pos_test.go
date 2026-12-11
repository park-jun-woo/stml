//ff:func feature=stml type=test control=sequence
//ff:what layoutPos — 뿌리 요소가 있으면 그 '<' 위치, 없으면 파일만 있는 위치
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestLayoutPos(t *testing.T) {
	root := diagnostic.Pos{File: "layouts/app.html", Line: 2, Col: 3}
	l := &Layout{File: "layouts/app.html", Elements: []*Element{{Pos: root}, {Pos: diagnostic.Pos{Line: 9}}}}
	if got := layoutPos(l); got != root {
		t.Errorf("with root: got %+v", got)
	}
	if got := layoutPos(&Layout{File: "layouts/empty.html"}); got != (diagnostic.Pos{File: "layouts/empty.html"}) {
		t.Errorf("empty: got %+v", got)
	}
}
