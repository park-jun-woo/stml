//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.htmlValue — class는 classes로 읽고, <input type>·<button type>의 닫힌 값 집합 밖은 값 위치에 STP-007
package stml

import (
	"fmt"
	"slices"
	"testing"
)

func TestHtmlValue(t *testing.T) {
	cases := []struct {
		src     string
		want    []string
		classes int
	}{
		{`<main class="card">x</main>`, nil, 1},
		{`<input type="text">`, nil, 0},
		{`<input type="color">`, []string{"STP-007@1:14"}, 0},
		{`<input placeholder="p">`, nil, 0},
		{`<button type="submit">x</button>`, nil, 0},
		{`<button type="button">x</button>`, nil, 0},
		{`<button type="reset">x</button>`, []string{"STP-007@1:15"}, 0},
		{`<button title="t">x</button>`, nil, 0},
	}
	for _, c := range cases {
		p, ds := ParsePage("p.html", []byte(c.src))
		var got []string
		for _, d := range ds {
			got = append(got, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
		}
		if !slices.Equal(got, c.want) || len(p.Elements[0].Classes) != c.classes {
			t.Errorf("%s: diags %v, want %v; classes %v", c.src, got, c.want, p.Elements[0].Classes)
		}
	}
}
