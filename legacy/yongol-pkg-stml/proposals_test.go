//ff:func feature=stml type=test control=iteration dimension=1
//ff:what proposals — 상위 10 제안을 gozhip·nisabit 실제 화면으로 다시 쓴 자료가 파싱·단독 검사 진단 0건
package stml

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
)

// TestProposals parses and checks every testdata/proposals/<id>-<name>/
// frontend directory: the screens of gozhip and nisabit rewritten in the
// vocabulary of one proposal of the gap analysis (§6, top 10). A screen the
// vocabulary cannot take yet keeps its honest form and is listed in known
// ("CODE file:line:col", parse and check diagnostics, lint included);
// every other directory must come out without a diagnostic. Remove an entry
// once the vocabulary or the rule is fixed.
func TestProposals(t *testing.T) {
	known := map[string][]string{}
	dirs, err := filepath.Glob(filepath.Join("testdata", "proposals", "*"))
	if err != nil || len(dirs) != 10 {
		t.Fatalf("proposal directories = %v (%v), want the 10 proposals", dirs, err)
	}
	for _, dir := range dirs {
		site, diags := ParseDir(dir)
		var got, msgs []string
		for _, d := range append(diags, Check(site)...) {
			rel, _ := filepath.Rel(dir, d.File)
			got = append(got, fmt.Sprintf("%s %s:%d:%d", d.Code, rel, d.Line, d.Col))
			msgs = append(msgs, d.Message)
		}
		if want := known[filepath.Base(dir)]; !slices.Equal(got, want) {
			t.Errorf("%s:\n got  %q\n      %q\n want %q", filepath.Base(dir), got, msgs, want)
		}
	}
}
