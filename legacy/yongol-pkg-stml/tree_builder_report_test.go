//ff:func feature=stml type=test control=iteration dimension=1
//ff:what treeBuilder.report — parse 단계 진단을 위치·수준·코드·문구·조언 그대로 차례로 쌓는다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestTreeBuilderReport(t *testing.T) {
	b := &treeBuilder{file: "p.html"}
	p := diagnostic.Pos{File: "p.html", Line: 3, Col: 7}
	b.report(p, diagnostic.LevelCheck, CodeSyntax, "msg one", "advice one")
	b.report(diagnostic.Pos{File: "p.html", Line: 1, Col: 1}, diagnostic.LevelLint, CodeOverride, "msg two", "")
	want := []diagnostic.Diagnostic{
		{Pos: p, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeSyntax, Message: "msg one", Advice: "advice one"},
		{Pos: diagnostic.Pos{File: "p.html", Line: 1, Col: 1}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelLint, Code: CodeOverride, Message: "msg two"},
	}
	if len(b.diags) != len(want) {
		t.Fatalf("report kept %d diagnostics, want %d", len(b.diags), len(want))
	}
	for i := range want {
		if d := b.diags[i]; d.Pos != want[i].Pos || d.Phase != want[i].Phase || d.Level != want[i].Level || d.Code != want[i].Code || d.Message != want[i].Message || d.Advice != want[i].Advice {
			t.Errorf("diags[%d] = %+v, want %+v", i, d, want[i])
		}
	}
}
