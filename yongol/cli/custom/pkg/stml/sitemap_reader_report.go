//ff:func feature=stml type=util control=sequence
//ff:what sitemapReader.report — parse 단계 진단 하나를 쌓는다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// report appends one parse diagnostic.
func (r *sitemapReader) report(p diagnostic.Pos, code, msg, advice string) {
	r.diags = append(r.diags, parseDiag(p, code, msg, advice))
}
