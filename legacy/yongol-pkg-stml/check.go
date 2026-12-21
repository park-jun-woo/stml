//ff:func feature=stml type=rule control=iteration dimension=2
//ff:what Check — 파싱된 Site를 단독 규칙(STV-*·STL-*) 표 전체로 검사한다
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Check runs every single-SSOT rule on site and returns the diagnostics in
// position order. site must come from a parse without check-level
// diagnostics. Cross checks against OpenAPI, features, manifest and TANGDOWN
// are not here (RULES.md "교차 규칙").
func Check(site *Site) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, r := range rules {
		level, _ := diagnostic.CodeLevel(r.ID)
		for _, f := range r.Detect(site) {
			diags = append(diags, diagnostic.Diagnostic{Pos: f.Pos, Phase: diagnostic.PhaseValidate, Level: level, Code: r.ID, Message: f.Message, Advice: f.Advice})
		}
	}
	diagnostic.Sort(diags)
	return diags
}
