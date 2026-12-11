//ff:func feature=stml type=test control=iteration dimension=1
//ff:what scanAttrs — 속성마다 이름·값 바이트 범위(따옴표·맨값·값 없음·'/'·맨 앞 '='·여러 줄·한글·닫히지 않은 태그), 토크나이저와 같은 속성
package stml

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func TestScanAttrs(t *testing.T) {
	cases := []struct {
		raw  string
		want string // name@keyStart="value"@valStart, "!" when valueless
	}{
		{`<main>`, ``},
		{`<br/>`, ``},
		{`<input disabled/>`, `disabled@7!`},
		{`<a href="x" b='y' c=z d>`, `href@3="x"@9 b@12="y"@15 c@18="z"@20 d@22!`},
		{`<a B=1 b=2>`, `B@3="1"@5 b@7="2"@9`},
		{"<a\n  data-x = \"1\"\r\n\tdata-y>", `data-x@5="1"@15 data-y@20!`},
		{`<a =x>`, `=x@3!`},
		{`<a / b>`, `b@5!`},
		{`<a b="&amp;"c>`, `b@3="&amp;"@6 c@12!`},
		{`<p data-이름="값">`, `data-이름@3="값"@16`},
		{`<a b="x`, `b@3="x"@6`},
		{`<a b`, `b@3!`},
		{`<a`, ``},
		{`<a b=c/>`, `b@3="c/"@5`},
	}
	// tokenizer renders the attributes x/net/html reports for a complete
	// tag ("-" for an incomplete one); scanned renders the spans the same
	// way (lower-cased, decoded) so the two can be compared. The tokenizer
	// keeps only the first of a repeated name (x/net v0.53+), while
	// scanAttrs reports every one (treeBuilder.attrs diagnoses STP-008), so
	// the comparison keeps the first scanned span of each name.
	tokenizer := func(raw []byte) string {
		z := html.NewTokenizer(bytes.NewReader(raw))
		if tt := z.Next(); tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			return "-"
		}
		var out []string
		for _, a := range z.Token().Attr {
			out = append(out, a.Key+"="+a.Val)
		}
		return strings.Join(out, " ")
	}
	render := func(raw []byte, s attrSpan) string {
		if s.hasValue {
			return fmt.Sprintf("%s@%d=%q@%d", raw[s.keyStart:s.keyEnd], s.keyStart, raw[s.valStart:s.valEnd], s.valStart)
		}
		return fmt.Sprintf("%s@%d!", raw[s.keyStart:s.keyEnd], s.keyStart)
	}
	appendFirst := func(out []string, seen map[string]bool, key, item string) []string {
		if seen[key] {
			return out
		}
		seen[key] = true
		return append(out, item)
	}
	for _, c := range cases {
		raw := []byte(c.raw)
		var got, decoded []string
		seen := map[string]bool{}
		for _, s := range scanAttrs(raw) {
			got = append(got, render(raw, s))
			key := strings.ToLower(string(raw[s.keyStart:s.keyEnd]))
			decoded = appendFirst(decoded, seen, key, key+"="+html.UnescapeString(string(raw[s.valStart:s.valEnd])))
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("scanAttrs(%q) = %s, want %s", c.raw, g, c.want)
		}
		if tok, d := tokenizer(raw), strings.Join(decoded, " "); tok != "-" && tok != d {
			t.Errorf("scanAttrs(%q) disagrees with the tokenizer: %s vs %s", c.raw, d, tok)
		}
	}
}
