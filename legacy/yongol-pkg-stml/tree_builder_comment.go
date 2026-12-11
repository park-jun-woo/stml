//ff:func feature=stml type=parser control=selection
//ff:what treeBuilder.comment — 주석을 버린다. 파일 끝까지 닫히지 않은 주석은 STP-002, 레거시 @override 주석은 STL-001(lint)
package stml

import (
	"bytes"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// comment drops a comment (raw is its source text). A comment that runs to
// the end of the file without "-->" swallowed the rest of the file, so it
// is a syntax error. A legacy "<!-- @override class=... -->" directive is
// reported (lint): look is decided in style.css and STML no longer carries
// them, so the directive has no effect.
func (b *treeBuilder) comment(data string, raw []byte, off int) {
	switch {
	case !bytes.HasSuffix(raw, []byte(">")):
		b.report(b.pos(off), diagnostic.LevelCheck, CodeSyntax, "comment is not closed; it hides the rest of the file", "Close it with -->")
	case strings.HasPrefix(strings.TrimSpace(data), "@override"):
		b.report(b.pos(off), diagnostic.LevelLint, CodeOverride, "@override comment is not read: look is decided in style.css", "Declare a component class in style.css @layer components and write class=\"<name>\" on the element, then delete the comment")
	}
}
