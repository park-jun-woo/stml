//ff:func feature=stml type=parser control=sequence
//ff:what treeBuilder.text — 공백이 아닌 글자를 공백을 접어 내용 한 칸으로 붙인다
package stml

import (
	"bytes"
	"strings"
)

// text adds a run of text with its whitespace collapsed. Whitespace-only
// runs are layout of the source file and are not kept.
func (b *treeBuilder) text(data string, raw []byte, off int) {
	collapsed := strings.Join(strings.Fields(data), " ")
	if collapsed == "" {
		return
	}
	lead := len(raw) - len(bytes.TrimLeft(raw, " \t\r\n\f"))
	b.append(htmlKid{Text: collapsed, Pos: b.pos(off + lead)})
}
