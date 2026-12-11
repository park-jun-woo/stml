//ff:func feature=stml type=util control=sequence
//ff:what decorator.report — check 수준 parse 진단 하나를 쌓는다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// report appends one check-level parse diagnostic.
func (d *decorator) report(p diagnostic.Pos, code, msg, advice string) {
	d.diags = append(d.diags, diagnostic.Diagnostic{Pos: p, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: code, Message: msg, Advice: advice})
}
