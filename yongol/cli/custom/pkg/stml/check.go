//ff:func feature=stml type=command control=iteration dimension=1
//ff:what Check — 파싱한 사이트에 단독 검사 규칙을 모두 돌려 validate 단계 진단을 돌려준다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// Check runs the standalone checks (GRAMMAR.md, checks) on a parsed site:
// ctx keys, routes, layouts, the sitemap and the component contracts. It
// needs no OpenAPI document and no style.css; yongol cross-checks those.
// Run it only on a site whose parse diagnostics are generable.
func Check(site *Site) []diagnostic.Diagnostic {
	if site == nil {
		return nil
	}
	f := buildFacts(site)
	var diags []diagnostic.Diagnostic
	for _, r := range rules {
		diags = append(diags, ruleDiags(r, f)...)
	}
	diagnostic.Sort(diags)
	return diags
}
