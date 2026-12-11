//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what parseTree — HTML 원문을 토큰으로 읽어 위치가 붙은 요소 트리(최상위 내용)를 만든다
package stml

import (
	"bytes"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
	"golang.org/x/net/html"
)

// parseTree tokenizes src with golang.org/x/net/html and builds the element
// tree with source positions. The tokenizer decides token boundaries; the
// tree is built here because html.Parse keeps no positions and silently
// repairs markup (implied end tags, foster parenting). Markup left after
// the last token (an unterminated tag) is a STP-002 diagnostic.
func parseTree(file string, src []byte) ([]Child, []diagnostic.Diagnostic) {
	b := &treeBuilder{file: file, lines: lineStarts(src)}
	z := html.NewTokenizer(bytes.NewReader(src))
	off := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		raw := bytes.Clone(z.Raw())
		b.token(tt, z.Token(), raw, off)
		off += len(raw)
	}
	if off < len(src) {
		b.report(b.pos(off), diagnostic.LevelCheck, CodeSyntax, "markup is not terminated before the end of the file", "Close the tag, quote or comment")
	}
	b.unclosed(b.stack)
	return b.top, b.diags
}
