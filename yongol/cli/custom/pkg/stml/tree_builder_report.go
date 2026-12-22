//ff:func feature=stml type=util control=sequence
//ff:what treeBuilder.report — parse 단계 진단 하나를 쌓는다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// report appends one parse diagnostic.
func (b *treeBuilder) report(p diagnostic.Pos, code, msg, advice string) {
	b.diags = append(b.diags, parseDiag(p, code, msg, advice))
}
