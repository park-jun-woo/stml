//ff:func feature=stml type=util control=sequence
//ff:what treeBuilder.report — parse 단계 진단 하나를 쌓는다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// report appends one parse diagnostic.
func (b *treeBuilder) report(p diagnostic.Pos, level diagnostic.Level, code, msg, advice string) {
	b.diags = append(b.diags, diagnostic.Diagnostic{Pos: p, Phase: diagnostic.PhaseParse, Level: level, Code: code, Message: msg, Advice: advice})
}
