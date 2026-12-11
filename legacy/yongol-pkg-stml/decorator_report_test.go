//ff:func feature=stml type=test control=iteration dimension=1
//ff:what decorator.report — 파싱 단계·check 수준 진단을 위치·코드·메시지·조언 그대로 쌓는다
package stml

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/diagnostic"
)

func TestReport(t *testing.T) {
	d := &decorator{kind: kindPage}
	in := []diagnostic.Pos{{File: "a.html", Line: 2, Col: 3}, {File: "b.html", Line: 4, Col: 5}}
	for i, p := range in {
		d.report(p, CodeValue, "msg", "advice")
		g := d.diags[i]
		if len(d.diags) != i+1 || g.Pos != p || g.Code != CodeValue || g.Message != "msg" || g.Advice != "advice" || g.Phase != diagnostic.PhaseParse || g.Level != diagnostic.LevelCheck {
			t.Errorf("report %d: got %+v", i, d.diags)
		}
	}
}
