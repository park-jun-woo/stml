//ff:func feature=stml type=parser control=sequence
//ff:what treeBuilder.comment — 주석을 버린다. 파일 끝까지 닫히지 않은 주석은 STP-002
package stml

import "bytes"

// comment drops a comment (raw is its source text). A comment that runs to
// the end of the file without "-->" swallowed the rest of the file, so it
// is a syntax error. Comments are never read.
func (b *treeBuilder) comment(raw []byte, off int) {
	if !bytes.HasSuffix(raw, []byte(">")) {
		b.report(b.pos(off), CodeSyntax, "comment is not closed; it hides the rest of the file", "Close it with -->")
	}
}
