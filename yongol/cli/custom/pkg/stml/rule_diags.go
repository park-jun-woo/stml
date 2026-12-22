//ff:func feature=stml type=util control=iteration dimension=1
//ff:what ruleDiags — 규칙 하나를 돌려 찾은 것을 그 코드의 validate 진단으로
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// ruleDiags runs r and turns its findings into diagnostics of its code.
func ruleDiags(r rule, f *facts) []diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(r.Code)
	var diags []diagnostic.Diagnostic
	for _, fd := range r.Detect(f) {
		diags = append(diags, diagnostic.Diagnostic{Pos: fd.Pos, Phase: diagnostic.PhaseValidate, Level: level, Code: r.Code, Message: fd.Message, Advice: fd.Advice})
	}
	return diags
}
