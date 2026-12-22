//ff:func feature=stml type=util control=sequence
//ff:what parseDiag — parse 단계 진단 하나(수준은 코드 글자에서)
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// parseDiag builds a parse-phase diagnostic; the level follows the code's
// kind letter.
func parseDiag(p diagnostic.Pos, code, msg, advice string) diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(code)
	return diagnostic.Diagnostic{Pos: p, Phase: diagnostic.PhaseParse, Level: level, Code: code, Message: msg, Advice: advice}
}
