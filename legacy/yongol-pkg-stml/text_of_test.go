//ff:func feature=stml type=test control=iteration dimension=1
//ff:what textOf — 요소 안 글자를 깊이 우선 문서 순서로 공백 하나씩 이어 붙인다(글자 없는 자식은 공백을 더하지 않음)
package stml

import "testing"

func TestTextOf(t *testing.T) {
	cases := []struct{ src, want string }{
		{`<p></p>`, ``},
		{`<p>a</p>`, `a`},
		{`<p>a <strong>b</strong> c</p>`, `a b c`},
		{`<p>a<input>b</p>`, `a b`},
		{`<p><input><br></p>`, ``},
		{`<p><span></span>a</p>`, `a`},
		{"<li><a> 이름 \n 변경 </a><ul><li>x</li></ul></li>", `이름 변경 x`},
		{`<p>&lt;b&gt; &amp; c</p>`, `<b> & c`},
	}
	for _, c := range cases {
		top, diags := parseTree("p.html", []byte(c.src))
		if len(diags) > 0 || len(top) != 1 {
			t.Fatalf("parseTree(%q) = %d top, %v", c.src, len(top), diags)
		}
		if got := textOf(top[0].Element); got != c.want {
			t.Errorf("textOf(%q) = %q, want %q", c.src, got, c.want)
		}
	}
}
