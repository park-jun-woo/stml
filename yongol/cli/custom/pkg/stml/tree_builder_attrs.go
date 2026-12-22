//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what treeBuilder.attrs — 시작 태그의 속성을 위치·바깥 따옴표와 함께 읽고, 같은 이름이 또 나오면 진단하고 뺀다
package stml

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

// attrs reads the attributes of the start tag in raw (at byte offset off).
// Names are lower-cased and values decoded as the tokenizer does, except
// data-in and data-out: their values are kept as written so block
// positions are exact byte positions (character references are not part
// of the block grammar). A repeated attribute is reported and only the
// first is kept.
func (b *treeBuilder) attrs(raw []byte, off int) []Attr {
	var out []Attr
	seen := map[string]bool{}
	for _, s := range scanAttrs(raw) {
		name := strings.ToLower(string(raw[s.keyStart:s.keyEnd]))
		val := string(raw[s.valStart:s.valEnd])
		if !rawValueAttrs[name] {
			val = html.UnescapeString(val)
		}
		a := Attr{Name: name, Value: val, Valueless: !s.hasValue, Quote: s.quote, Pos: b.pos(off + s.keyStart), ValuePos: b.pos(off + s.valStart)}
		if seen[a.Name] {
			b.report(a.Pos, CodeDuplicateAttr, fmt.Sprintf("%s is written twice; only the first is read", a.Name), "Keep one "+a.Name)
			continue
		}
		seen[a.Name] = true
		out = append(out, a)
	}
	return out
}
