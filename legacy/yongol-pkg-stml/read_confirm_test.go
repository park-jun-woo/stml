//ff:func feature=stml type=test control=iteration dimension=1
//ff:what readConfirm — data-confirm 값을 메시지로, "type-match"면 입력 일치 확인으로 읽고 속성 위치를 남긴다
package stml

import (
	"testing"
)

func TestReadConfirm(t *testing.T) {
	cases := []struct {
		src, msg  string
		typeMatch bool
		col       int
	}{
		{`<button data-confirm="Delete?">x</button>`, "Delete?", false, 9},
		{`<dialog data-confirm="type-match">x</dialog>`, "type-match", true, 9},
		{`<dialog data-confirm>x</dialog>`, "", false, 9},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(c.src))
		cf := p.Elements[0].Confirm
		if len(ds) != 0 || cf.Message != c.msg || cf.TypeMatch != c.typeMatch || cf.Pos.Col != c.col {
			t.Errorf("%s: diags %v; confirm %+v", c.src, ds, cf)
		}
	}
}
