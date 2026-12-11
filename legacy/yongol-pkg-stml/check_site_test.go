//ff:func feature=stml type=test-helper control=iteration dimension=1
//ff:what checkSite — 시험용 파일로 사이트를 파싱하고(파싱 진단이 있으면 실패) 단독 검사 진단의 "코드@줄:칸" 목록을 돌려준다
package stml

import (
	"fmt"
	"testing"
)

// checkSite parses files as one frontend directory, fails the test on any
// parse diagnostic, runs Check and returns the site and its diagnostics as
// "CODE@line:col" strings, in order.
func checkSite(t *testing.T, files map[string]string) (*Site, []string) {
	t.Helper()
	site, diags := ParseDir(writeSite(t, files))
	if len(diags) > 0 {
		t.Fatalf("parse diagnostics: %v", diags)
	}
	var out []string
	for _, d := range Check(site) {
		out = append(out, fmt.Sprintf("%s@%d:%d", d.Code, d.Line, d.Col))
	}
	return site, out
}
