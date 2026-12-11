//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what treeBuilder.close — 끝 태그로 같은 이름의 열린 요소를 닫는다(사이에 열린 것은 닫히지 않음, 짝 없는 끝 태그는 진단)
package stml

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

// close closes the innermost open element named tag. Elements opened
// inside it and not closed are reported; an end tag with no open element
// of that name is reported as stray.
func (b *treeBuilder) close(tag string, off int) {
	for i := len(b.stack) - 1; i >= 0; i-- {
		if b.stack[i].Tag == tag {
			b.unclosed(b.stack[i+1:])
			b.stack = b.stack[:i]
			return
		}
	}
	b.report(b.pos(off), diagnostic.LevelCheck, CodeSyntax, fmt.Sprintf("</%s> has no open <%s>", tag, tag), "Remove the end tag or open the element it closes (void elements such as <input> take no end tag)")
}
