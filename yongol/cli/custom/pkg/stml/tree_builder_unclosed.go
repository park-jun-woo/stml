//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what treeBuilder.unclosed — 끝 태그 없이 남은 요소마다 진단을 낸다
package stml

import "fmt"

// unclosed reports every element of els as missing its end tag. HTML would
// close some of them implicitly; STML does not guess where they end.
func (b *treeBuilder) unclosed(els []*htmlNode) {
	for _, n := range els {
		b.report(n.Pos, CodeSyntax, fmt.Sprintf("<%s> is not closed", n.Tag), fmt.Sprintf("Add </%s> where the element ends", n.Tag))
	}
}
