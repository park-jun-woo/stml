//ff:func feature=stml type=test-helper control=iteration dimension=1
//ff:what siteCodes — 프런트 폴더를 CLI처럼 읽어(ParseDir, check 진단 없으면 Check) 진단 코드 목록을 돌려준다
package stml

import "github.com/park-jun-woo/stml/yongol/cli/custom/pkg/diagnostic"

// siteCodes parses dir as the CLI does, runs the checks when the parse
// has no check-level diagnostic, and returns every code reported.
func siteCodes(dir string) []string {
	site, diags := ParseDir(dir)
	if diagnostic.Generable(diags) {
		diags = append(diags, Check(site)...)
	}
	var out []string
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}
