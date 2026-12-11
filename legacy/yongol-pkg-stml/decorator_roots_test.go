//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.roots — 페이지·레이아웃 파일의 최상위 요소를 읽어 돌려주고, 뿌리 밖 글·뿌리 없음·두 번째 뿌리는 STP-009
package stml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestRoots(t *testing.T) {
	cases := []struct {
		name, src string
		layout    bool
		want      []string
		roots     int
		advice    string
	}{
		{"one root", `<main><p>x</p></main>`, false, nil, 1, ""},
		{"empty page", ``, false, []string{"STP-009@0:0"}, 0, "A page file"},
		{"empty layout", ``, true, []string{"STP-009@0:0"}, 0, "A layout file"},
		{"text only", `hi`, false, []string{"STP-009@0:0", "STP-009@1:1"}, 0, ""},
		{"text before root", `hi <main></main>`, false, []string{"STP-009@1:1"}, 1, ""},
		{"two roots", `<main></main><main></main>`, true, []string{"STP-009@1:14"}, 2, "A layout file"},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(c.src))
		els := p.Elements
		if c.layout {
			l, lds := ParseLayout("app.html", []byte(c.src))
			els, ds = l.Elements, lds
		}
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || len(els) != c.roots || (c.advice != "" && !strings.HasPrefix(ds[0].Advice, c.advice)) {
			t.Errorf("%s: diags %v, want %v; roots %d, want %d", c.name, ds, c.want, len(els), c.roots)
		}
	}
}
